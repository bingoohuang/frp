package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"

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

// localConns tracks live connections accepted by the local SOCKS5 listener.
var localConns = newLocalConnTracker()

type localConnEntry struct {
	id         uint64
	clientAddr string
	destAddr   string
	rewritten  string
	username   string
	startedAt  time.Time
	bytesIn    uint64
	bytesOut   uint64
}

type localConnTracker struct {
	mu    sync.Mutex
	next  uint64
	conns map[uint64]*localConnEntry
}

func newLocalConnTracker() *localConnTracker {
	return &localConnTracker{conns: make(map[uint64]*localConnEntry)}
}

func (t *localConnTracker) wrapListener(ln net.Listener) net.Listener {
	return &trackedListener{Listener: ln, tracker: t}
}

type trackedListener struct {
	net.Listener
	tracker *localConnTracker
}

func (l *trackedListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return l.tracker.wrapConn(conn), nil
}

func (t *localConnTracker) wrapConn(conn net.Conn) net.Conn {
	t.mu.Lock()
	t.next++
	entry := &localConnEntry{
		id:         t.next,
		clientAddr: tcpAddrKey(conn.RemoteAddr()),
		startedAt:  time.Now(),
	}
	t.conns[entry.id] = entry
	t.mu.Unlock()
	return &trackedConn{Conn: conn, tracker: t, entry: entry}
}

type trackedConn struct {
	net.Conn
	tracker *localConnTracker
	entry   *localConnEntry
	closed  sync.Once
}

func (c *trackedConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.tracker.addBytes(c.entry, uint64(n), true)
	return n, err
}

func (c *trackedConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.tracker.addBytes(c.entry, uint64(n), false)
	return n, err
}

func (c *trackedConn) Close() error {
	err := c.Conn.Close()
	c.closed.Do(func() { c.tracker.remove(c.entry.id) })
	return err
}

func (t *localConnTracker) addBytes(entry *localConnEntry, n uint64, in bool) {
	if n == 0 {
		return
	}
	t.mu.Lock()
	if _, ok := t.conns[entry.id]; ok {
		if in {
			entry.bytesIn += n
		} else {
			entry.bytesOut += n
		}
	}
	t.mu.Unlock()
}

func (t *localConnTracker) remove(id uint64) {
	t.mu.Lock()
	delete(t.conns, id)
	t.mu.Unlock()
}

func (t *localConnTracker) update(req *gosocks5.Request, rewritten string) {
	if req == nil || req.RemoteAddr == nil {
		return
	}
	addr := net.JoinHostPort(req.RemoteAddr.IP.String(), strconv.Itoa(req.RemoteAddr.Port))
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, entry := range t.conns {
		if entry.clientAddr != addr {
			continue
		}
		if req.DestAddr != nil {
			entry.destAddr = req.DestAddr.Address()
		}
		if rewritten != "" && rewritten != entry.destAddr {
			entry.rewritten = rewritten
		}
		if req.AuthContext != nil {
			entry.username = req.AuthContext.Payload["Username"]
		}
		return
	}
}

func (t *localConnTracker) snapshot() []uiLocalConn {
	t.mu.Lock()
	out := make([]uiLocalConn, 0, len(t.conns))
	now := time.Now()
	for _, entry := range t.conns {
		out = append(out, uiLocalConn{
			ID:              entry.id,
			ClientAddr:      entry.clientAddr,
			DestAddr:        entry.destAddr,
			Rewritten:       entry.rewritten,
			Username:        entry.username,
			StartedAt:       entry.startedAt.Format(time.RFC3339),
			DurationSeconds: int64(now.Sub(entry.startedAt).Seconds()),
			BytesIn:         entry.bytesIn,
			BytesOut:        entry.bytesOut,
		})
	}
	t.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func tcpAddrKey(addr net.Addr) string {
	if tcp, ok := addr.(*net.TCPAddr); ok {
		return net.JoinHostPort(tcp.IP.String(), strconv.Itoa(tcp.Port))
	}
	return addr.String()
}

type trackedRuleSet struct {
	tracker *localConnTracker
}

func (r *trackedRuleSet) Allow(ctx context.Context, req *gosocks5.Request) (context.Context, bool) {
	rewritten, _ := ctx.Value(rewrittenAddrKey{}).(string)
	r.tracker.update(req, rewritten)
	return ctx, true
}

func startSocks5(cfg *localProxyConfig) (net.Listener, error) {
	s5cfg := &gosocks5.Config{
		Logger: log.New(io.Discard, "", 0),
		Rules:  &trackedRuleSet{tracker: localConns},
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
	tracked := localConns.wrapListener(ln)
	go func() {
		if err := server.Serve(tracked); err != nil && !errors.Is(err, net.ErrClosed) {
			log.Printf("socks5 server stopped: %v", err)
		}
	}()
	return tracked, nil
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
