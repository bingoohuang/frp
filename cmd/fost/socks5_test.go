package main

import (
	"bytes"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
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

func TestStartSocks5_TracksActiveConnections(t *testing.T) {
	echoLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen echo: %v", err)
	}
	defer echoLn.Close()
	go func() {
		for {
			c, err := echoLn.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				_, _ = io.Copy(c, c)
			}()
		}
	}()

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

	client, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("dial socks5: %v", err)
	}
	defer client.Close()
	_ = client.SetDeadline(time.Now().Add(5 * time.Second))

	// SOCKS5 greeting with username/password auth.
	if _, err := client.Write([]byte{0x05, 0x01, 0x02}); err != nil {
		t.Fatalf("send greeting: %v", err)
	}
	method := make([]byte, 2)
	if _, err := io.ReadFull(client, method); err != nil || method[1] != 0x02 {
		t.Fatalf("unexpected auth method: %v, %v", method, err)
	}
	auth := append([]byte{0x01, byte(len("Guest"))}, []byte("Guest")...)
	auth = append(auth, byte(len("Guest123")))
	auth = append(auth, []byte("Guest123")...)
	if _, err := client.Write(auth); err != nil {
		t.Fatalf("send auth: %v", err)
	}
	authResp := make([]byte, 2)
	if _, err := io.ReadFull(client, authResp); err != nil || authResp[1] != 0x00 {
		t.Fatalf("unexpected auth response: %v, %v", authResp, err)
	}

	echoPort := echoLn.Addr().(*net.TCPAddr).Port
	req := []byte{0x05, 0x01, 0x00, 0x01, 127, 0, 0, 1, byte(echoPort >> 8), byte(echoPort)}
	if _, err := client.Write(req); err != nil {
		t.Fatalf("send connect request: %v", err)
	}
	reply := make([]byte, 10)
	if _, err := io.ReadFull(client, reply); err != nil || reply[1] != 0x00 {
		t.Fatalf("unexpected connect reply: %v, %v", reply, err)
	}

	if _, err := client.Write([]byte("hello")); err != nil {
		t.Fatalf("write echo payload: %v", err)
	}
	echoed := make([]byte, 5)
	if _, err := io.ReadFull(client, echoed); err != nil || !bytes.Equal(echoed, []byte("hello")) {
		t.Fatalf("unexpected echo: %q, %v", echoed, err)
	}

	wantDest := net.JoinHostPort("127.0.0.1", strconv.Itoa(echoPort))
	var found uiLocalConn
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		for _, c := range localConns.snapshot() {
			if c.DestAddr == wantDest {
				found = c
				break
			}
		}
		if found.ID != 0 && found.BytesIn >= 5 && found.BytesOut >= 5 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if found.ID == 0 {
		t.Fatalf("active connection not tracked, snapshot=%+v", localConns.snapshot())
	}
	if found.Username != "Guest" {
		t.Errorf("username = %q, want Guest", found.Username)
	}
	if found.ClientAddr == "" || found.StartedAt == "" {
		t.Errorf("missing clientAddr or startedAt: %+v", found)
	}
	if found.BytesIn < 5 || found.BytesOut < 5 {
		t.Errorf("traffic not counted: in=%d out=%d", found.BytesIn, found.BytesOut)
	}

	_ = client.Close()
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		still := false
		for _, c := range localConns.snapshot() {
			if c.ID == found.ID {
				still = true
				break
			}
		}
		if !still {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("closed connection %d still in snapshot", found.ID)
}
