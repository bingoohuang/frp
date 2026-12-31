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

package iprewrite

import (
	"net/netip"
	"testing"

	"github.com/stretchr/testify/require"

	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func intPtr(v int) *int { return &v }

func TestNewAndRewrite(t *testing.T) {
	rewriter, err := New([]v1.IPRewriteConfig{
		{From: "10.1.0.0", To: "127.0.0.1"},
		{From: "10.1.0.0/16", To: "127.0.0.2", ToPort: intPtr(8080)},
		{From: "2001:db8::/32", To: "::1", ToPort: intPtr(9090)},
	})
	require.NoError(t, err)

	tests := []struct {
		name     string
		addr     string
		port     int
		wantAddr string
		wantPort int
	}{
		{name: "exact IP wins over CIDR and keeps port", addr: "10.1.0.0", port: 6000, wantAddr: "127.0.0.1", wantPort: 6000},
		{name: "CIDR rewrites IP and port", addr: "10.1.2.3", port: 6000, wantAddr: "127.0.0.2", wantPort: 8080},
		{name: "IPv6 CIDR", addr: "2001:db8::1", port: 6000, wantAddr: "::1", wantPort: 9090},
		{name: "unmatched address unchanged", addr: "192.168.1.1", port: 6000, wantAddr: "192.168.1.1", wantPort: 6000},
		{name: "IPv4-mapped IPv6 matches IPv4 rule", addr: "::ffff:10.1.0.0", port: 6000, wantAddr: "127.0.0.1", wantPort: 6000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			addr, port := rewriter.Rewrite(netip.MustParseAddr(tc.addr), tc.port)
			require.Equal(t, tc.wantAddr, addr.String())
			require.Equal(t, tc.wantPort, port)
		})
	}
}

func TestRewriteNilRewriterAndInvalidAddr(t *testing.T) {
	var rewriter *Rewriter
	addr, port := rewriter.Rewrite(netip.MustParseAddr("10.1.0.0"), 6000)
	require.Equal(t, "10.1.0.0", addr.String())
	require.Equal(t, 6000, port)

	empty, err := New(nil)
	require.NoError(t, err)
	addr, port = empty.Rewrite(netip.Addr{}, 6000)
	require.False(t, addr.IsValid())
	require.Equal(t, 6000, port)
}

func TestNewInvalidConfigs(t *testing.T) {
	tests := []struct {
		name      string
		configs   []v1.IPRewriteConfig
		wantError string
	}{
		{
			name:      "empty from",
			configs:   []v1.IPRewriteConfig{{From: "", To: "127.0.0.1"}},
			wantError: "ipRewrites[0]: invalid from IP or CIDR",
		},
		{
			name:      "invalid CIDR",
			configs:   []v1.IPRewriteConfig{{From: "10.1.0.0/33", To: "127.0.0.1"}},
			wantError: "ipRewrites[0]: invalid from IP or CIDR",
		},
		{
			name:      "invalid to",
			configs:   []v1.IPRewriteConfig{{From: "10.1.0.0", To: "not-an-ip"}},
			wantError: "ipRewrites[0]: invalid to IP",
		},
		{
			name:      "zone not allowed",
			configs:   []v1.IPRewriteConfig{{From: "fe80::1%eth0", To: "::1"}},
			wantError: "ipRewrites[0]: invalid from IP or CIDR",
		},
		{
			name:      "address family mismatch",
			configs:   []v1.IPRewriteConfig{{From: "10.1.0.0/16", To: "::1"}},
			wantError: "same IP family",
		},
		{
			name:      "toPort zero",
			configs:   []v1.IPRewriteConfig{{From: "10.1.0.0", To: "127.0.0.1", ToPort: intPtr(0)}},
			wantError: "invalid toPort 0",
		},
		{
			name:      "toPort too large",
			configs:   []v1.IPRewriteConfig{{From: "10.1.0.0", To: "127.0.0.1", ToPort: intPtr(65536)}},
			wantError: "invalid toPort 65536",
		},
		{
			name: "second rule invalid",
			configs: []v1.IPRewriteConfig{
				{From: "10.1.0.0", To: "127.0.0.1"},
				{From: "10.2.0.0", To: "127.0.0.2", ToPort: intPtr(-1)},
			},
			wantError: "ipRewrites[1]: invalid toPort -1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(tc.configs)
			require.ErrorContains(t, err, tc.wantError)
		})
	}
}

func TestRewriteDoesNotMutateConfigToPort(t *testing.T) {
	toPort := intPtr(8080)
	rewriter, err := New([]v1.IPRewriteConfig{{From: "10.1.0.0/16", To: "127.0.0.1", ToPort: toPort}})
	require.NoError(t, err)
	_, port := rewriter.Rewrite(netip.MustParseAddr("10.1.0.1"), 6000)
	require.Equal(t, 8080, port)
	require.Equal(t, 8080, *toPort)
}
