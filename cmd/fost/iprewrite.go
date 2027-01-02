package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"

	gosocks5 "github.com/armon/go-socks5"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/net/iprewrite"
)

// ipRewriteList 实现 flag.Value，允许重复传入 -ipRewrites 按声明顺序添加规则。
type ipRewriteList []v1.IPRewriteConfig

func (l *ipRewriteList) String() string {
	if l == nil {
		return ""
	}
	return fmt.Sprintf("%v", []v1.IPRewriteConfig(*l))
}

func (l *ipRewriteList) Set(value string) error {
	cfg, err := parseIPRewrite(value)
	if err != nil {
		return err
	}
	*l = append(*l, cfg)
	return nil
}

// parseIPRewrite 解析 from=<ip|cidr>,to=<ip>[,toPort=<port>]（分隔符也支持 &，键顺序不限）
// 或简写 from:to[:toPort]，并复用 frp 的规则校验。
func parseIPRewrite(raw string) (v1.IPRewriteConfig, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "=") {
		return parseIPRewriteShorthand(raw)
	}
	var cfg v1.IPRewriteConfig
	seen := make(map[string]bool)
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '&' }) {
		key, value, ok := strings.Cut(part, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		if !ok || value == "" {
			return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites entry %q: expected from=<ip|cidr>,to=<ip>[,toPort=<port>]", raw)
		}
		if seen[key] {
			return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites entry %q: duplicate %q", raw, key)
		}
		seen[key] = true
		switch key {
		case "from":
			cfg.From = value
		case "to":
			cfg.To = value
		case "toport":
			port, err := strconv.Atoi(value)
			if err != nil {
				return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites toPort %q: %w", value, err)
			}
			cfg.ToPort = &port
		default:
			return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites entry %q: unknown field %q", raw, key)
		}
	}
	if _, err := iprewrite.New([]v1.IPRewriteConfig{cfg}); err != nil {
		return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites entry %q: %w", raw, err)
	}
	return cfg, nil
}

// parseIPRewriteShorthand 解析 from:to[:toPort]，枚举 ':' 位置作为分隔符，
// 兼容 IPv6 与 CIDR 自身包含的冒号。
func parseIPRewriteShorthand(raw string) (v1.IPRewriteConfig, error) {
	var firstErr error
	pos := 0
	for {
		i := strings.IndexByte(raw[pos:], ':')
		if i < 0 {
			break
		}
		i += pos
		pos = i + 1
		from := strings.TrimSpace(raw[:i])
		toPart := strings.TrimSpace(raw[i+1:])
		if !validRewriteFrom(from) {
			continue
		}

		candidates := make([]v1.IPRewriteConfig, 0, 2)
		if j := strings.LastIndexByte(toPart, ':'); j >= 0 {
			if port, err := strconv.Atoi(toPart[j+1:]); err == nil {
				candidates = append(candidates, v1.IPRewriteConfig{
					From:   from,
					To:     strings.TrimSpace(toPart[:j]),
					ToPort: &port,
				})
			}
		}
		candidates = append(candidates, v1.IPRewriteConfig{From: from, To: toPart})
		for _, cfg := range candidates {
			if _, err := iprewrite.New([]v1.IPRewriteConfig{cfg}); err == nil {
				return cfg, nil
			} else if firstErr == nil {
				firstErr = err
			}
		}
	}
	if firstErr != nil {
		return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites entry %q: %w", raw, firstErr)
	}
	return v1.IPRewriteConfig{}, fmt.Errorf("invalid ipRewrites entry %q: expected from:to[:toPort] or from=<ip|cidr>,to=<ip>[,toPort=<port>]", raw)
}

func validRewriteFrom(s string) bool {
	if p, err := netip.ParsePrefix(s); err == nil {
		return p.Addr().Zone() == ""
	}
	addr, err := netip.ParseAddr(s)
	return err == nil && addr.Zone() == ""
}

// rewrittenAddrKey carries the rewritten target address through the SOCKS5 request context.
type rewrittenAddrKey struct{}

// socks5AddressRewriter 将 frp 的 ipRewrites 规则接入本地 SOCKS5 监听。
type socks5AddressRewriter struct {
	rewriter *iprewrite.Rewriter
}

func (r *socks5AddressRewriter) Rewrite(
	ctx context.Context,
	req *gosocks5.Request,
) (context.Context, *gosocks5.AddrSpec) {
	dest := req.DestAddr
	if dest == nil || dest.FQDN != "" {
		return ctx, dest
	}
	ip, ok := netip.AddrFromSlice(dest.IP)
	if !ok {
		return ctx, dest
	}
	newIP, port := r.rewriter.Rewrite(ip, dest.Port)
	rewritten := &gosocks5.AddrSpec{IP: net.IP(newIP.AsSlice()), Port: port}
	return context.WithValue(ctx, rewrittenAddrKey{}, rewritten.Address()), rewritten
}

var _ flag.Value = (*ipRewriteList)(nil)
