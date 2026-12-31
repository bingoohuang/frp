package main

import (
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestParseLocalProxy_SpecifiedPort(t *testing.T) {
	cfg, err := parseLocalProxy("socks5://Guest:Guest123@:62780")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cfg.Type != "socks5" || cfg.Username != "Guest" || cfg.Password != "Guest123" {
		t.Fatalf("unexpected auth: %+v", cfg)
	}
	if cfg.Host != "" || cfg.Port != 62780 {
		t.Fatalf("unexpected listen addr host=%q port=%d", cfg.Host, cfg.Port)
	}
}

func TestParseLocalProxy_PortZero(t *testing.T) {
	cfg, err := parseLocalProxy("socks5://Guest:Guest123@:0")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cfg.Port != 0 {
		t.Fatalf("port 0 should be preserved, got %d", cfg.Port)
	}
}

func TestParseLocalProxy_HostAndRandomPort(t *testing.T) {
	cfg, err := parseLocalProxy("socks5://Guest:Guest123@127.0.0.1:0")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != 0 {
		t.Fatalf("unexpected listen addr host=%q port=%d", cfg.Host, cfg.Port)
	}
}

func TestParseLocalProxy_MissingPort(t *testing.T) {
	if _, err := parseLocalProxy("socks5://Guest:Guest123@localhost"); err == nil {
		t.Fatal("expected error for missing port")
	}
}

func TestStartSocks5_RandomPort(t *testing.T) {
	cfg, err := parseLocalProxy("socks5://Guest:Guest123@127.0.0.1:0")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	ln, err := startSocks5(cfg)
	if err != nil {
		t.Fatalf("start socks5: %v", err)
	}
	defer ln.Close()
	applyListenAddr(cfg, ln)

	if cfg.Port <= 0 {
		t.Fatalf("expected allocated listen port, got %d", cfg.Port)
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.Port))
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial allocated socks5 port: %v", err)
	}
	conn.Close()
}

func TestWriteTempConfig_ResolvedRandomListenPort(t *testing.T) {
	plugin := &localProxyConfig{
		Type:     "socks5",
		Username: "Guest",
		Password: "Guest123",
		Host:     "127.0.0.1",
		Port:     34567, // 模拟 @:0 解析后的真实端口
	}
	cfg, err := writeTempConfig("tcp://example.com:9000?token=t", []string{"tcp://auto_uuid/portmap=0:0"}, plugin)
	if err != nil {
		t.Fatalf("write config: %v", err)
	}
	defer os.Remove(cfg.Path)

	if len(cfg.Proxies) != 1 {
		t.Fatalf("expected 1 proxy, got %d", len(cfg.Proxies))
	}
	if cfg.Proxies[0].LocalPort != 34567 {
		t.Errorf("localPort = %d, want 34567", cfg.Proxies[0].LocalPort)
	}
	if cfg.Proxies[0].RemotePort != 0 {
		t.Errorf("remotePort = %d, want 0", cfg.Proxies[0].RemotePort)
	}
	if !strings.HasPrefix(cfg.Proxies[0].Name, "proxy_34567_") {
		t.Errorf("auto_uuid should include resolved local port, got %q", cfg.Proxies[0].Name)
	}
}
