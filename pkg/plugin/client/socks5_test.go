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

//go:build !frps

package client

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	gosocks5 "github.com/armon/go-socks5"
	"github.com/stretchr/testify/require"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/net/iprewrite"
)

func TestSocks5AddressRewriter(t *testing.T) {
	toPort := 8080
	rewriter, err := iprewrite.New([]v1.IPRewriteConfig{
		{From: "10.1.0.0", To: "127.0.0.1"},
		{From: "10.1.0.0/16", To: "127.0.0.2", ToPort: &toPort},
	})
	require.NoError(t, err)

	ar := &socks5AddressRewriter{rewriter: rewriter}
	ctx := context.Background()

	req := &gosocks5.Request{DestAddr: &gosocks5.AddrSpec{IP: net.ParseIP("10.1.0.0"), Port: 6000}}
	_, got := ar.Rewrite(ctx, req)
	require.Equal(t, "127.0.0.1", got.IP.String())
	require.Equal(t, 6000, got.Port)
	require.Empty(t, got.FQDN)

	req = &gosocks5.Request{DestAddr: &gosocks5.AddrSpec{IP: net.ParseIP("10.1.2.3"), Port: 6000}}
	_, got = ar.Rewrite(ctx, req)
	require.Equal(t, "127.0.0.2", got.IP.String())
	require.Equal(t, 8080, got.Port)

	req = &gosocks5.Request{DestAddr: &gosocks5.AddrSpec{FQDN: "example.com", Port: 6000}}
	_, got = ar.Rewrite(ctx, req)
	require.Equal(t, "example.com", got.FQDN)
	require.Equal(t, 6000, got.Port)
}

func TestSocks5PluginRewritesConnectDestination(t *testing.T) {
	require := require.New(t)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(err)
	defer ln.Close()

	_, portStr, err := net.SplitHostPort(ln.Addr().String())
	require.NoError(err)
	targetPort, err := strconv.Atoi(portStr)
	require.NoError(err)

	echoErr := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			echoErr <- err
			return
		}
		defer conn.Close()
		buf := make([]byte, 4)
		if _, err = io.ReadFull(conn, buf); err != nil {
			echoErr <- err
			return
		}
		_, err = conn.Write(buf)
		echoErr <- err
	}()

	rewriter, err := iprewrite.New([]v1.IPRewriteConfig{{From: "10.1.0.0", To: "127.0.0.1"}})
	require.NoError(err)
	p, err := NewSocks5Plugin(PluginContext{IPRewriter: rewriter}, &v1.Socks5PluginOptions{})
	require.NoError(err)
	defer p.Close()

	clientConn, serverConn := net.Pipe()
	defer clientConn.Close()
	go p.Handle(context.Background(), &ConnectionInfo{Conn: serverConn})
	require.NoError(clientConn.SetDeadline(time.Now().Add(5 * time.Second)))

	// SOCKS5 握手：不使用认证。
	_, err = clientConn.Write([]byte{0x05, 0x01, 0x00})
	require.NoError(err)
	greeting := make([]byte, 2)
	_, err = io.ReadFull(clientConn, greeting)
	require.NoError(err)
	require.Equal([]byte{0x05, 0x00}, greeting)

	// CONNECT 到 10.1.0.0:<targetPort>，只有经过改写后才能连通。
	connectReq := []byte{0x05, 0x01, 0x00, 0x01, 10, 1, 0, 0}
	connectReq = binary.BigEndian.AppendUint16(connectReq, uint16(targetPort))
	_, err = clientConn.Write(connectReq)
	require.NoError(err)
	reply := make([]byte, 10)
	_, err = io.ReadFull(clientConn, reply)
	require.NoError(err)
	require.Equal(byte(0x00), reply[1])

	_, err = clientConn.Write([]byte("ping"))
	require.NoError(err)
	echo := make([]byte, 4)
	_, err = io.ReadFull(clientConn, echo)
	require.NoError(err)
	require.Equal("ping", string(echo))
	require.NoError(<-echoErr)
}
