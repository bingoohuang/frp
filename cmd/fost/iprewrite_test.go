package main

import (
	"context"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"

	gosocks5 "github.com/armon/go-socks5"

	"github.com/fatedier/frp/pkg/config"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/net/iprewrite"
)

func withIPRewrites(t *testing.T, rules ipRewriteList) {
	t.Helper()
	prev := ipRewrites
	ipRewrites = rules
	t.Cleanup(func() { ipRewrites = prev })
}

func TestParseIPRewrite_Valid(t *testing.T) {
	cases := []struct {
		raw    string
		from   string
		to     string
		toPort int // 0 表示未设置
	}{
		{"from=10.1.0.0,to=127.0.0.1", "10.1.0.0", "127.0.0.1", 0},
		{"from=10.1.0.0/16,to=127.0.0.1,toPort=8080", "10.1.0.0/16", "127.0.0.1", 8080},
		{"toPort=8080&to=127.0.0.1&from=10.1.0.0", "10.1.0.0", "127.0.0.1", 8080},
		{"from=fd00::/8,to=::1,toPort=65535", "fd00::/8", "::1", 65535},
		{"from=10.0.0.1, to=127.0.0.1 , toPort=1", "10.0.0.1", "127.0.0.1", 1},
		{"10.1.0.0:127.0.0.1", "10.1.0.0", "127.0.0.1", 0},
		{"10.1.0.0/16:127.0.0.1", "10.1.0.0/16", "127.0.0.1", 0},
		{"10.1.0.0:127.0.0.1:8080", "10.1.0.0", "127.0.0.1", 8080},
		{"10.1.0.0/16:127.0.0.1:8080", "10.1.0.0/16", "127.0.0.1", 8080},
		{"fd00::/8:::1", "fd00::/8", "::1", 0},
		{"fd00::/8:::1:8080", "fd00::/8", "::1", 8080},
	}
	for _, tc := range cases {
		got, err := parseIPRewrite(tc.raw)
		if err != nil {
			t.Errorf("parseIPRewrite(%q): unexpected error: %v", tc.raw, err)
			continue
		}
		if got.From != tc.from || got.To != tc.to {
			t.Errorf("parseIPRewrite(%q) = from %q to %q, want %q to %q", tc.raw, got.From, got.To, tc.from, tc.to)
		}
		if tc.toPort == 0 {
			if got.ToPort != nil {
				t.Errorf("parseIPRewrite(%q): unexpected toPort %d", tc.raw, *got.ToPort)
			}
		} else if got.ToPort == nil || *got.ToPort != tc.toPort {
			t.Errorf("parseIPRewrite(%q): toPort = %v, want %d", tc.raw, got.ToPort, tc.toPort)
		}
	}
}

func TestParseIPRewrite_Invalid(t *testing.T) {
	cases := []string{
		"",
		"from=10.1.0.0",
		"to=127.0.0.1",
		"from=10.1.0.0,to=127.0.0.1,foo=bar",
		"from=10.1.0.0,from=10.1.0.0,to=127.0.0.1",
		"from=bad-ip,to=127.0.0.1",
		"from=10.1.0.0,to=bad-ip",
		"from=10.1.0.0,to=::1",
		"from=10.1.0.0,to=127.0.0.1,toPort=0",
		"from=10.1.0.0,to=127.0.0.1,toPort=65536",
		"from=10.1.0.0,to=127.0.0.1,toPort=abc",
		"from=fe80::1%eth0,to=::1",
		"10.1.0.0:127.0.0.1:0",
		"10.1.0.0:127.0.0.1:65536",
		"10.1.0.0:::1",
		"10.1.0.0:127.0.0.1:8080:9000",
	}
	for _, raw := range cases {
		if _, err := parseIPRewrite(raw); err == nil {
			t.Errorf("parseIPRewrite(%q): expected error, got nil", raw)
		}
	}
}

func TestIPRewriteList_SetOrder(t *testing.T) {
	var list ipRewriteList
	if err := list.Set("from=10.1.0.0/16,to=127.0.0.1"); err != nil {
		t.Fatalf("first Set: %v", err)
	}
	if err := list.Set("from=10.1.1.1,to=127.0.0.2,toPort=8080"); err != nil {
		t.Fatalf("second Set: %v", err)
	}
	if err := list.Set("from=bad,to=127.0.0.1"); err == nil {
		t.Fatal("expected error for invalid rule")
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 rules, got %d", len(list))
	}
	if list[0].From != "10.1.0.0/16" || list[1].From != "10.1.1.1" {
		t.Errorf("unexpected rule order: %+v", list)
	}
}

func TestWriteTempConfig_IPRewrites(t *testing.T) {
	withIPRewrites(t, ipRewriteList{
		{From: "10.1.0.0/16", To: "127.0.0.1"},
		{From: "10.2.0.0/16", To: "127.0.0.1", ToPort: ptrInt(8080)},
	})

	cfg, err := writeTempConfig("tcp://example.com:9000?token=test_token",
		[]string{"tcp://auto_uuid?portmap=8080:8081"}, nil)
	if err != nil {
		t.Fatalf("writeTempConfig: %v", err)
	}
	defer os.Remove(cfg.Path)

	content, err := os.ReadFile(cfg.Path)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	s := string(content)
	if strings.Index(s, "[[ipRewrites]]") > strings.Index(s, "[[proxies]]") || !strings.Contains(s, "[[ipRewrites]]") {
		t.Fatalf("[[ipRewrites]] must appear before [[proxies]]:\n%s", s)
	}
	if strings.Count(s, "[[ipRewrites]]") != 2 {
		t.Errorf("expected 2 [[ipRewrites]] sections:\n%s", s)
	}
	if !strings.Contains(s, `from="10.1.0.0/16"`) || !strings.Contains(s, `to="127.0.0.1"`) {
		t.Errorf("first rule missing:\n%s", s)
	}
	if !strings.Contains(s, `from="10.2.0.0/16"`) || !strings.Contains(s, "toPort=8080") {
		t.Errorf("second rule missing:\n%s", s)
	}

	// 使用 frp 自身配置加载器验证生成的 TOML 能被严格解析并通过校验。
	res, err := config.LoadClientConfigResult(cfg.Path, true)
	if err != nil {
		t.Fatalf("frp LoadClientConfigResult: %v", err)
	}
	if len(res.Common.IPRewrites) != 2 {
		t.Fatalf("frp parsed %d ipRewrites, want 2", len(res.Common.IPRewrites))
	}
	if res.Common.IPRewrites[1].ToPort == nil || *res.Common.IPRewrites[1].ToPort != 8080 {
		t.Errorf("frp parsed toPort = %v, want 8080", res.Common.IPRewrites[1].ToPort)
	}
}

func TestSocks5AddressRewriter(t *testing.T) {
	rw, err := iprewrite.New([]v1.IPRewriteConfig{
		{From: "10.1.0.0/16", To: "127.0.0.1", ToPort: ptrInt(8080)},
		{From: "fd00::/8", To: "::1"},
	})
	if err != nil {
		t.Fatalf("iprewrite.New: %v", err)
	}
	adapter := &socks5AddressRewriter{rewriter: rw}

	cases := []struct {
		addr     *gosocks5.AddrSpec
		wantIP   string
		wantPort int
	}{
		{&gosocks5.AddrSpec{IP: net.ParseIP("10.1.2.3"), Port: 9000}, "127.0.0.1", 8080},
		{&gosocks5.AddrSpec{IP: net.ParseIP("fd00::1"), Port: 9000}, "::1", 9000},
		{&gosocks5.AddrSpec{IP: net.ParseIP("192.168.1.1"), Port: 9000}, "192.168.1.1", 9000},
		{&gosocks5.AddrSpec{FQDN: "example.com", IP: net.ParseIP("10.1.2.3"), Port: 9000}, "10.1.2.3", 9000},
	}
	for _, tc := range cases {
		_, got := adapter.Rewrite(context.Background(), &gosocks5.Request{DestAddr: tc.addr})
		ip, ok := netip.AddrFromSlice(got.IP)
		if !ok || ip.Unmap().String() != tc.wantIP || got.Port != tc.wantPort {
			t.Errorf("Rewrite(%v) = %v:%d, want %s:%d", tc.addr, ip.Unmap(), got.Port, tc.wantIP, tc.wantPort)
		}
		if tc.addr.FQDN != "" && got.FQDN != tc.addr.FQDN {
			t.Errorf("Rewrite(%v) changed FQDN to %q", tc.addr, got.FQDN)
		}
	}
}

func ptrInt(v int) *int { return &v }
