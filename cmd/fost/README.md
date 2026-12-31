# fost = frp + gost

v2版本，不再包含 gost ,使得编译包更小。gost 提供的 socks5 代理功能改为本地监听，再经 frp 做 TCP 端口映射。

```bash
sudo fost -srv install -S tcp://xxx.cloud-ip.cc:12345/token=token123 -P tcp://auto_uuid/portmap=62780:19406 -L socks5://Guest:Guest123@:62780
```

随机端口示例（本地与 frp 远端都由系统分配可用端口）：

```bash
sudo fost -srv install -S tcp://xxx.cloud-ip.cc:12345/token=token123 -P tcp://auto_uuid/portmap=0:0 -L socks5://Guest:Guest123@:0
```

1. `-srv install` 表示安装为系统服务（亦可用环境变量 `SRV=install`；短写 `i`）。安装/卸载写入 `/usr/local/`，需要 `sudo`
2. `fost` 为可执行文件名
3. `tcp://xxx.cloud-ip.cc:12345/token=token123` 为 frp 服务器地址
4. `tcp://auto_uuid/portmap=62780:19406` 为 frp 代理配置, 将本地端口 62780 映射到服务端端口 19406。`portmap=0:0` 表示把 `-L` 的本地监听端口映射到 frps 随机可用端口。`auto_uuid` 会把本地监听端口写入 proxy 名称（`proxy_<localPort>_...`），指定端口时重启后保持不变
5. `socks5://Guest:Guest123@:62780` 在本地启动 socks5 代理；`:0` 表示随机可用端口，实际端口会打印到日志。授权用户名为 Guest，密码为 Guest123
6. `-ipRewrites` 可选，配置目标 IP/端口改写规则（可重复传入；亦支持 `-ipRewrite`、`-ipRewites` 别名），详见下方说明

### 目标 IP 改写（-ipRewrites）

```bash
sudo fost -srv install \
  -S tcp://xxx.cloud-ip.cc:12345/token=token123 \
  -P tcp://auto_uuid/portmap=0:0 \
  -L socks5://Guest:Guest123@:0 \
  -ipRewrites 'from=10.1.0.0/16,to=127.0.0.1,toPort=8080' \
  -ipRewrites 'from=10.2.0.0,to=127.0.0.1'
```

每条规则的参数：

- `from`（必填）：精确 IP 或 CIDR 网段，如 `10.1.0.0`、`10.1.0.0/16`、`fd00::/8`
- `to`（必填）：改写后的 IP，需与 `from` 地址族一致
- `toPort`（可选）：改写后的端口，范围 `1..65535`；不填时保留原端口

分隔符可用 `,` 或 `&`，键顺序不限，例如 `from=10.1.0.0,to=127.0.0.1,toPort=8080` 与 `toPort=8080&to=127.0.0.1&from=10.1.0.0` 等价。

也支持更简洁的 `from:to[:toPort]` 写法，例如：

```bash
-ipRewrite 10.1.0.0:127.0.0.1
-ipRewrite 10.1.0.0/16:127.0.0.1:8080
```

规则按传入顺序匹配，**首次命中**生效；仅改写 IP 字面量目标，域名目标保持原样。

`fost` 会同时把规则写入生成的 frp 配置的 `[[ipRewrites]]`（供 frp 的 `socks5` / `http_proxy` 插件生效），并应用到本地 `-L socks5://` 监听。仅在启动时生效；更多 frp 侧语义见 `doc/client_ip_rewrite.md`。

仅校验参数时也会检查改写规则：

```bash
./fost -check -S 'tcp://host:7000/token=xxx' -P 'tcp://auto/portmap=8080:0' \
  -ipRewrites 'from=10.1.0.0/16,to=127.0.0.1,toPort=8080'
```

随机端口时日志示例：

```
socks5 listening on [::]:54321 (port 54321)
frp proxy proxy_54321_...: local 54321 -> remote (random, waiting for allocation)
frp remote listening on xxx.cloud-ip.cc:23456 (port 23456) for proxy proxy_54321_...
```

卸载系统服务：

```bash
sudo fost -srv uninstall
```

## Windows 构建与服务安装

### 1. 构建 fost.exe

在 frp 仓库根目录执行，需要 Go 1.26.0 或更新版本，不需要 CGO：

```bash
make fost
```

服务依赖已固定为 ngg 提交 `3ebdece134dd1b7b740590f84ed31d3f6bda6ce6`：

```text
github.com/bingoohuang/ngg/service v0.0.0-20261105034808-3ebdece134dd
```

下载依赖并确认版本：

```bash
go mod download
go list -m github.com/bingoohuang/ngg/service
```

**在 macOS/Linux 上交叉编译 Windows 版本：**

VMware Fusion 中的 Win11 ARM64 使用以下命令：

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build -tags=frpc -trimpath -ldflags="-s -w" -o dist/windows_arm64/fost.exe ./cmd/fost
```

Intel/AMD 的 x64 Windows 使用以下命令：

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags=frpc -trimpath -ldflags="-s -w" -o dist/windows_amd64/fost.exe ./cmd/fost
```

`go build` 会自动创建输出目录。可检查构建信息中的依赖版本、`GOOS` 和 `GOARCH`：

```bash
go version -m dist/windows_arm64/fost.exe
```

**直接在 Windows PowerShell 中编译：**

安装对应架构的 Go 后，在本项目目录执行：

```powershell
$env:CGO_ENABLED = '0'
go mod download
go build -tags=frpc -trimpath -ldflags='-s -w' -o fost.exe ./cmd/fost
```

此命令默认生成与 Go 工具链架构一致的程序；`go env GOARCH` 可查看架构。
若要明确指定目标，可在构建前设置 `$env:GOOS = 'windows'`，并设置
`$env:GOARCH = 'arm64'`（Win11 ARM64）或 `'amd64'`（x64 Windows）。

### 2. 安装为 Windows 服务

将对应架构的程序复制到 Win11，例如 `C:\Users\Archy\Desktop\share_win11\fost.exe`。
请保留文件名 **`fost.exe`**，安装器会使用该名称生成服务名 `fost`。

**以管理员身份运行 PowerShell**，进入程序所在目录后执行：

```powershell
cd C:\Users\Archy\Desktop\share_win11
.\fost.exe -srv install `
  -S 'tcp://frps.example.com:10070?token=REPLACE_WITH_YOUR_TOKEN' `
  -P 'tcp://auto?portmap=33780:33792' `
  -L 'socks5://Guest:ChangeMe123@127.0.0.1:33780'
```

将服务器地址、token、用户名和密码替换为自己的配置。示例将本地 SOCKS5 的
`33780` 端口映射到 frps 的 `33792` 端口；frps 应允许使用该远端端口。
命令中的 URL 使用引号包裹，避免 PowerShell 解释其中的特殊字符。
SOCKS5 用户名或密码若含 `@`、`:`、`#` 等 URL 特殊字符，需要先做 URL 百分号编码。

安装器会复制程序到 `C:\Program Files\fost\fost.exe`，注册为自动启动服务，
保存服务专用环境变量 `SRV=daemon`，然后启动服务。
重复执行安装命令会先卸载已有服务；已停止的服务也支持重新安装。
安装失败时程序返回非零退出码，可用 `$LASTEXITCODE` 查看。

### 3. 检查状态和日志

```powershell
Get-Service fost
sc.exe qc fost
Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Services\fost' |
  Select-Object ImagePath, Environment
```

正常情况下：

- `Get-Service` 显示 `Running`。
- `BINARY_PATH_NAME` 指向带引号的 `"C:\Program Files\fost\fost.exe"`，后面是业务参数。
- `Environment` 包含 `SRV=daemon`。

工作进程以 `C:\Program Files\fost` 为工作目录，并自动创建 `log` 子目录。
运行中的标准输出和标准错误写入 `dump.log.tmp`；该进程退出后转存为 `dump.log`。
查看最新日志：

```powershell
Get-Content 'C:\Program Files\fost\log\dump.log.tmp' -Tail 80 -Wait
```

如果当前工作进程已经退出，可查看：

```powershell
Get-Content 'C:\Program Files\fost\log\dump.log' -Tail 80
```

`Running` 表示服务已启动；还需在日志中确认 frp 登录和代理启动成功，并从客户端验证远端代理连接。

### 4. 停止、启动、更新和卸载

以下命令同样需要管理员 PowerShell：

```powershell
Stop-Service fost
Start-Service fost
Restart-Service fost
```

更新时，先停止服务，将新编译的 `fost.exe` 放回安装源目录
（例如桌面的 `share_win11`），再执行第 2 步的安装命令。

卸载时，在安装源目录执行：

```powershell
.\fost.exe -srv uninstall
```

### 服务入口约定

`cmd/fost/main.go` 在 `main()` 最开始调用 `bootstrapServiceFlag()`，再调用
`autoload.Run()`。`bootstrapServiceFlag()` 把 `-srv` 参数转为 `SRV` 环境变量并重新
执行自身，使 `autoload` 在包初始化阶段即可识别（Go 按导入路径字典序初始化包，
`autoload` 会先于本包逻辑执行）。Windows 服务回调必须等待 Go 包初始化完成，
不能在 `init()` 中阻塞运行服务。`autoload.Run()` 在 daemon 进程中负责服务生命周期，
在普通工作进程中直接返回，然后运行 SOCKS5 和 frp 业务逻辑。

### 验证记录

2026-11-05 已在 VMware Fusion 的 Win11 ARM64 上验证服务安装、`Running` 状态、
通过 frp 映射的 SOCKS5 代理完成 HTTP 请求、停止后的进程清理、再次启动、停止后重装和卸载。
Windows 原生回归测试（含初始化阶段防阻塞用例）通过。


## Windows / macOS 图形安装包

frp 仓库仅包含 `fost` 命令源码，下列 `make win` / `make mac` 打包目标和 `packaging`
脚本位于原独立项目 `poc/golang2/fost.v2`，以下内容供使用对应安装包时参考。

在原项目目录运行（需要 Go，Windows 打包还需 `zip`）：

```sh
make win                  # dist/fost-windows.zip，自动选择 amd64 / arm64
make mac                  # dist/fost-darwin.tar.gz，支持 Intel / Apple Silicon
```

两个目标均只生成一个通用安装包，固定包含两种架构，不再使用 `ARCHES` 参数。

Windows：推荐解压 `fost-windows.zip`，双击 `install.cmd`，接受 UAC 提权。
安装界面自动检测 Windows 原生架构（兼容 32 位 PowerShell），选择 amd64 或 arm64 程序。
请完整解压，保留 `bin` 子目录；文件缺失、损坏或架构不匹配时会在运行前提示。

填写 Server（`-S`）、可选 Local proxy（`-L`）以及每行一条的 Proxies（`-P`），
点击 **Install service**。需要 Windows PowerShell 5.1 和桌面环境。
服务安装到 `C:\Program Files\fost`，日志位于其 `log` 目录。

macOS：解压 `fost-darwin.tar.gz`，打开 `Fost Setup.app`，在同一个窗口填写 Server、Local proxy 和所有 Proxies，
应用内的安装启动程序和 fost 均包含 x86_64、arm64 两种架构，由 macOS 自动选择。
点击 Install service 后输入管理员密码。安装到 `/usr/local/fost`，日志位于 `/usr/local/fost/log`。
应用仅作本地临时签名、未公证；分发时请按组织要求签名和公证。

两种安装方式均先校验参数，再注册并启动系统服务，随系统启动。
重新安装会替换已有 fost 服务及其参数。卸载可重新打开安装界面选择 Uninstall；
卸载保留日志。请保留原始安装包，不要在服务安装目录内运行安装向导。
服务参数包含 token/密码，管理员可读取系统服务配置。

命令行也可仅验证参数（不安装或启动代理）：

```sh
./fost -check -S 'tcp://host:7000/token=xxx' -P 'tcp://auto/portmap=8080:0'
```

图形向导报告成功表示服务管理器已接受启动请求；上游连接是否成功请查看日志。
