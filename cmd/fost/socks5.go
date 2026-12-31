package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"strconv"

	gosocks5 "github.com/armon/go-socks5"

	"github.com/fatedier/frp/pkg/util/net/iprewrite"
)

// localProxyConfig 表示 -L 解析后的本地出站代理配置。
type localProxyConfig struct {
	Type     string
	Username string
	Password string
	Host     string // 监听地址，空表示所有网卡
	Port     int    // 0 表示由系统分配随机可用端口
}

func parseLocalProxy(localProxy string) (*localProxyConfig, error) {
	if localProxy == "" {
		return nil, nil
	}
	u, err := url.Parse(localProxy)
	if err != nil {
		return nil, fmt.Errorf("failed to parse -L URL: %w", err)
	}
	// 格式: socks5://Guest:Guest123@:62780 或 socks5://Guest:Guest123@:0
	if u.Scheme == "" {
		return nil, fmt.Errorf("invalid -L format: scheme required, e.g. socks5://user:pass@:port")
	}
	portStr := u.Port()
	if portStr == "" {
		return nil, fmt.Errorf("invalid -L format: port required, e.g. socks5://user:pass@:port (0 for random)")
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid -L port %q: %w", portStr, err)
	}
	if port < 0 || port > 65535 {
		return nil, fmt.Errorf("invalid -L port %d: must be 0..65535", port)
	}
	username := ""
	password := ""
	if u.User != nil {
		username = u.User.Username()
		password, _ = u.User.Password()
	}
	return &localProxyConfig{
		Type:     u.Scheme,
		Username: username,
		Password: password,
		Host:     u.Hostname(),
		Port:     port,
	}, nil
}

func (c *localProxyConfig) listenAddr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func startSocks5(cfg *localProxyConfig) (net.Listener, error) {
	s5cfg := &gosocks5.Config{
		Logger: log.New(io.Discard, "", 0),
	}
	if cfg.Username != "" || cfg.Password != "" {
		s5cfg.Credentials = gosocks5.StaticCredentials(map[string]string{cfg.Username: cfg.Password})
	}
	if len(ipRewrites) > 0 {
		rw, err := iprewrite.New(ipRewrites)
		if err != nil {
			return nil, err
		}
		s5cfg.Rewriter = &socks5AddressRewriter{rewriter: rw}
	}
	server, err := gosocks5.New(s5cfg)
	if err != nil {
		return nil, fmt.Errorf("create socks5 server: %w", err)
	}
	ln, err := net.Listen("tcp", cfg.listenAddr())
	if err != nil {
		return nil, fmt.Errorf("listen socks5 on %s: %w", cfg.listenAddr(), err)
	}
	go func() {
		if err := server.Serve(ln); err != nil && !errors.Is(err, net.ErrClosed) {
			log.Printf("socks5 server stopped: %v", err)
		}
	}()
	return ln, nil
}

func applyListenAddr(cfg *localProxyConfig, ln net.Listener) {
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return
	}
	cfg.Port = addr.Port
	if addr.IP != nil && !addr.IP.IsUnspecified() {
		cfg.Host = addr.IP.String()
	}
}
