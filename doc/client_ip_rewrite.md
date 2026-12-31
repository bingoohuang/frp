# 客户端目标 IP 改写

## 背景

`socks5` 和 `http_proxy` 客户端插件属于「动态目标」代理：目标地址来自每个客户端请求，而不是 `frpc.toml`。在某些场景（例如测试环境或内网地址转换）中，需要在 frpc 拨号本地目标之前改写目标 IP/端口。

本文档描述 frpc 的全局目标地址改写功能。

## 适用范围

| 代理 / 插件 | 目标来源 | 是否支持 |
| --- | --- | --- |
| `socks5` 插件 | SOCKS5 CONNECT 请求中的目标地址 | 支持 |
| `http_proxy` 插件（CONNECT 与普通 HTTP） | HTTP 请求 Host / CONNECT 授权地址 | 支持 |
| `tcp`、`udp`、`stcp`、`xtcp`、`sudp` | 配置中的 `localIP` / `localPort` | 不支持，直接修改配置即可 |
| `http2https`、`https2http`、`https2https`、`http2http` | 插件配置中的 `localAddr` | 不支持，目标为静态地址 |
| `static_file`、`unix_domain_socket` | 本地文件路径 / socket | 不支持，非 IP 目标 |
| `virtual_net` | TUN IP 路由 | 不支持，属于 IP 层 NAT/路由，是另一层抽象 |

仅改写 IP 字面量形式的目标；域名请求保持原样，避免改变 DNS 解析和隐式主机名语义。

## 配置

规则在 `frpc.toml` 顶层全局配置（挂载在 `ClientCommonConfig` 上）：

```toml
serverAddr = "127.0.0.1"
serverPort = 7000

[[ipRewrites]]
from = "10.1.0.0"
to = "127.0.0.1"

[[ipRewrites]]
from = "10.1.0.0/16"
to = "127.0.0.1"
toPort = 8080

[[proxies]]
name = "socks5"
type = "tcp"
remotePort = 6000
[proxies.plugin]
type = "socks5"

[[proxies]]
name = "http_proxy"
type = "tcp"
remotePort = 6001
[proxies.plugin]
type = "http_proxy"
```

`[[ipRewrites]]` 字段说明：

- `from`（必填）：精确 IP 地址或 CIDR 网段。不带 `/` 的 IP 视为 `/32`（IPv4）或 `/128`（IPv6）。
- `to`（必填）：改写后的 IP 地址，必须与 `from` 的地址族一致（同为 IPv4 或同为 IPv6）。
- `toPort`（可选）：改写后的端口，范围 `1..65535`。未配置时保持原目标端口。

### 匹配语义

- 按声明顺序依次匹配，**首次命中**的规则生效。
- 没有规则命中时，保持原目标 IP 和端口不变。
- 改写发生在拨号本地目标之前：
  - `socks5`：通过 `gosocks5.Config.Rewriter`，在认证之后（域名请求还会先做 DNS 解析）、`Rules.Allow` 与 `handleConnect` 之前执行。
  - `http_proxy`：CONNECT 请求改写 `req.URL.Host`，普通 HTTP 请求在克隆出的 `http.Transport.DialContext` 中改写拨号地址。
- 认证（`socks5` 用户名密码、`http_proxy` Basic Auth）在改写之前完成。HTTP `Host` 头与 TLS SNI 保持原值，仅拨号使用的 IP/端口发生变化。

## 生效与热重载行为

首期版本中 `ipRewrites` **仅在启动时生效**：

- 规则在 frpc 启动时根据启动时的 `ClientCommonConfig` 编译一次，并通过 `PluginContext` 注入 `socks5` / `http_proxy` 插件实例。
- `frpc` 热重载（`/api/reload`）不会重建未发生变化的代理，只有代理配置变化才会替换代理/插件；`PreparePluginReload()` 仅对实现 `reloadablePlugin` 的插件调用 `Reload()`，而 `socks5` 和 `http_proxy` 并未实现该接口。
- 为避免「重载看似成功但实际仍使用旧规则」的静默失效，`ReloadFromFile` 会拒绝任何与启动时 `svr.common.IPRewrites` 不一致的 `ipRewrites` 变更，返回 `configmgmt.ErrInvalidArgument`（`/api/reload` 对应 HTTP 400），并提示重启 frpc 生效。
- 其他 common 配置字段以及代理/访客配置的变更仍可正常热重载。

后续版本可考虑引入共享的原子更新规则快照或插件 `Reload()` 支持，以实现热更新。

## 校验与兼容性

- `frpc verify -c frpc.toml` 默认启用 `--strict_config=true`，会通过 `validateIPRewrites` 校验 `ipRewrites`（语法、地址族、`toPort` 范围）。
- 旧版 frpc 在严格模式下会把包含 `[[ipRewrites]]` 的配置视为未知字段并报错；新版 frpc 能正常接受不含 `ipRewrites` 的旧配置，行为不变。
- `/api/reload` 默认 `strictConfig=false`，仅影响未知字段报错；`ipRewrites` 变更检测始终生效。
- 由于规则是全局的，会影响该 frpc 实例中的所有 `socks5` / `http_proxy` 代理，没有按代理隔离的规则。
- 改写功能适用于受控环境；将不可信客户端请求改写至内网地址会改变实际网络边界，请谨慎使用。

## 实现概览

- `pkg/config/v1/client.go`：`IPRewriteConfig` 与 `ClientCommonConfig.IPRewrites`。
- `pkg/config/v1/validation/client.go`：`ValidateClientCommonConfig` 中调用 `validateIPRewrites`。
- `pkg/util/net/iprewrite`：编译后不可变、并发安全的 `Rewriter`。
- `pkg/plugin/client/plugin.go`：`PluginContext.IPRewriter`。
- `client/proxy/proxy.go`：创建代理插件时编译启动时的 `clientCfg.IPRewrites`，经 `PluginContext` 传入。
- `pkg/plugin/client/socks5.go`、`pkg/plugin/client/http_proxy.go`：拨号前应用改写。
- `client/config_manager.go`：拒绝修改 `ipRewrites` 的热重载。

## 测试

- 单元测试覆盖 `iprewrite` 的规则解析与匹配、`validateIPRewrites`、`socks5`/`http_proxy` 改写（含域名请求、认证、`Host` 保持）以及 `ReloadFromFile` 对 `ipRewrites` 变更的拒绝。
- E2E 测试覆盖带全局 `[[ipRewrites]]` 的 `socks5` 与 `http_proxy`。
