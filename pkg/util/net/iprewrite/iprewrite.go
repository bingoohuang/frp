// Copyright 2026 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package iprewrite 编译并应用动态目标客户端插件的目标 IP 改写规则。
package iprewrite

import (
	"fmt"
	"net/netip"

	v1 "github.com/fatedier/frp/pkg/config/v1"
)

type rule struct {
	from   netip.Prefix
	to     netip.Addr
	toPort *int
}

// Rewriter 保存预编译的改写规则，构造后不可变，可并发使用。
type Rewriter struct {
	rules []rule
}

// New 按声明顺序编译配置的规则，首次命中的规则生效。
func New(configs []v1.IPRewriteConfig) (*Rewriter, error) {
	rules := make([]rule, 0, len(configs))
	for i, cfg := range configs {
		r, err := parseRule(cfg)
		if err != nil {
			return nil, fmt.Errorf("ipRewrites[%d]: %w", i, err)
		}
		rules = append(rules, r)
	}
	return &Rewriter{rules: rules}, nil
}

func parseRule(cfg v1.IPRewriteConfig) (rule, error) {
	from, err := parseFrom(cfg.From)
	if err != nil {
		return rule{}, err
	}
	to, err := netip.ParseAddr(cfg.To)
	if err != nil || to.Zone() != "" {
		return rule{}, fmt.Errorf("invalid to IP %q", cfg.To)
	}
	to = to.Unmap()
	if from.Addr().Is4() != to.Is4() {
		return rule{}, fmt.Errorf("from %q and to %q must have the same IP family", cfg.From, cfg.To)
	}
	if cfg.ToPort != nil && (*cfg.ToPort < 1 || *cfg.ToPort > 65535) {
		return rule{}, fmt.Errorf("invalid toPort %d, must be in 1..65535", *cfg.ToPort)
	}
	var toPort *int
	if cfg.ToPort != nil {
		p := *cfg.ToPort
		toPort = &p
	}
	return rule{from: from, to: to, toPort: toPort}, nil
}

func parseFrom(s string) (netip.Prefix, error) {
	if p, err := netip.ParsePrefix(s); err == nil {
		if p.Addr().Zone() != "" {
			return netip.Prefix{}, fmt.Errorf("invalid from CIDR %q: zone is not allowed", s)
		}
		return p.Masked(), nil
	}
	addr, err := netip.ParseAddr(s)
	if err != nil || addr.Zone() != "" {
		return netip.Prefix{}, fmt.Errorf("invalid from IP or CIDR %q", s)
	}
	addr = addr.Unmap()
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}

// Rewrite 返回 addr 改写后的地址和端口；没有规则命中时返回原值。
func (r *Rewriter) Rewrite(addr netip.Addr, port int) (netip.Addr, int) {
	if r == nil || !addr.IsValid() {
		return addr, port
	}
	addr = addr.Unmap()
	for _, rule := range r.rules {
		if rule.from.Contains(addr) {
			if rule.toPort != nil {
				port = *rule.toPort
			}
			return rule.to, port
		}
	}
	return addr, port
}
