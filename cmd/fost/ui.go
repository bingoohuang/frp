package main

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bingoohuang/ngg/ver"
	"github.com/gorilla/mux"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"

	"github.com/fatedier/frp/client"
	httppkg "github.com/fatedier/frp/pkg/util/http"
	netpkg "github.com/fatedier/frp/pkg/util/net"
	"github.com/fatedier/frp/pkg/util/version"
)

const maxUILogLines = 500

var (
	secretPattern = regexp.MustCompile(`(?i)(token|password|passwd|secret)\s*[=:]\s*[^\s&;"',]+`)
	ansiPattern   = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
)

// logBuffer captures standard log output in a bounded ring and redacts secrets.
type logBuffer struct {
	mu      sync.Mutex
	lines   []string
	partial string
	secrets []string
}

func newLogBuffer(secrets []string) *logBuffer {
	clean := make([]string, 0, len(secrets))
	for _, s := range secrets {
		if s != "" {
			clean = append(clean, s)
		}
	}
	return &logBuffer{secrets: clean}
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	full := b.partial + string(p)
	parts := strings.Split(full, "\n")
	b.partial = parts[len(parts)-1]
	for _, line := range parts[:len(parts)-1] {
		b.append(strings.TrimRight(line, "\r"))
	}
	return len(p), nil
}

func (b *logBuffer) append(line string) {
	if line == "" {
		return
	}
	line = b.redact(line)
	if len(b.lines) >= maxUILogLines {
		copy(b.lines, b.lines[1:])
		b.lines[len(b.lines)-1] = line
		return
	}
	b.lines = append(b.lines, line)
}

func (b *logBuffer) addSecret(s string) {
	if s == "" {
		return
	}
	b.mu.Lock()
	b.secrets = append(b.secrets, s)
	b.mu.Unlock()
}

func (b *logBuffer) redact(line string) string {
	line = ansiPattern.ReplaceAllString(line, "")
	for _, s := range b.secrets {
		if s != "" {
			line = strings.ReplaceAll(line, s, "***")
		}
	}
	return secretPattern.ReplaceAllString(line, "$1=***")
}

func (b *logBuffer) Snapshot(tail int, keyword string) []string {
	b.mu.Lock()
	all := append([]string(nil), b.lines...)
	b.mu.Unlock()
	if keyword != "" {
		kw := strings.ToLower(keyword)
		filtered := make([]string, 0, len(all))
		for _, line := range all {
			if strings.Contains(strings.ToLower(line), kw) {
				filtered = append(filtered, line)
			}
		}
		all = filtered
	}
	if tail > 0 && len(all) > tail {
		all = all[len(all)-tail:]
	}
	return all
}

type uiState struct {
	startedAt       time.Time
	serverHost      string
	serverPort      string
	localProxy      *localProxyConfig
	localListenAddr string
	proxies         []proxySpec
	ipRewrites      ipRewriteList
	admin           *frpConfig
	serviceMode     string
	logs            *logBuffer
	proc            *process.Process
}

type uiInfoResp struct {
	Version     string        `json:"version"`
	FrpVersion  string        `json:"frpVersion"`
	GoVersion   string        `json:"goVersion"`
	OS          string        `json:"os"`
	Arch        string        `json:"arch"`
	Hostname    string        `json:"hostname"`
	StartedAt   string        `json:"startedAt"`
	Uptime      int64         `json:"uptimeSeconds"`
	ServiceMode string        `json:"serviceMode"`
	Server      uiServerInfo  `json:"server"`
	LocalProxy  uiLocalProxy  `json:"localProxy"`
	Proxies     []uiProxySpec `json:"proxies"`
	IPRewrites  []uiIPRewrite `json:"ipRewrites"`
	Admin       uiAdminInfo   `json:"admin"`
}

type uiServerInfo struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type uiLocalProxy struct {
	Enabled    bool   `json:"enabled"`
	Type       string `json:"type"`
	ListenAddr string `json:"listenAddr"`
	Username   string `json:"username"`
	HasAuth    bool   `json:"hasAuth"`
}

type uiProxySpec struct {
	Name            string `json:"name"`
	Type            string `json:"type"`
	LocalPort       int    `json:"localPort"`
	RemotePort      int    `json:"remotePort"`
	RequestedRandom bool   `json:"requestedRandom"`
}

type uiIPRewrite struct {
	From   string `json:"from"`
	To     string `json:"to"`
	ToPort *int   `json:"toPort,omitempty"`
}

type uiAdminInfo struct {
	Addr    string `json:"addr"`
	Port    int    `json:"port"`
	User    string `json:"user"`
	HasAuth bool   `json:"hasAuth"`
}

type uiProxyStatus struct {
	Name            string `json:"name"`
	Type            string `json:"type"`
	Status          string `json:"status"`
	Err             string `json:"err"`
	LocalAddr       string `json:"localAddr"`
	RemoteAddr      string `json:"remoteAddr"`
	Plugin          string `json:"plugin"`
	RequestedRandom bool   `json:"requestedRandom"`
}

type uiLocalConn struct {
	ID              uint64 `json:"id"`
	ClientAddr      string `json:"clientAddr"`
	DestAddr        string `json:"destAddr"`
	Rewritten       string `json:"rewritten,omitempty"`
	Username        string `json:"username,omitempty"`
	StartedAt       string `json:"startedAt"`
	DurationSeconds int64  `json:"durationSeconds"`
	BytesIn         uint64 `json:"bytesIn"`
	BytesOut        uint64 `json:"bytesOut"`
}

type uiStatusResp struct {
	Connected        bool            `json:"connected"`
	StartedAt        string          `json:"startedAt"`
	Uptime           int64           `json:"uptimeSeconds"`
	Process          uiProcessInfo   `json:"process"`
	LocalProxy       uiLocalProxy    `json:"localProxy"`
	LocalConnections []uiLocalConn   `json:"localConnections"`
	Summary          uiSummary       `json:"summary"`
	Proxies          []uiProxyStatus `json:"proxies"`
}

type uiProcessInfo struct {
	CPUPercent float64 `json:"cpuPercent"`
	MemUsed    uint64  `json:"memUsed"`
	MemTotal   uint64  `json:"memTotal"`
	Goroutines int     `json:"goroutines"`
	PID        int     `json:"pid"`
}

type uiSummary struct {
	Total          int `json:"total"`
	Running        int `json:"running"`
	Waiting        int `json:"waiting"`
	Error          int `json:"error"`
	RandomTotal    int `json:"randomTotal"`
	RandomResolved int `json:"randomResolved"`
}

type uiLogsResp struct {
	Lines []string `json:"lines"`
}

func newUIState(server string, cfg *frpConfig, plugin *localProxyConfig, listenAddr string, serviceMode string, logs *logBuffer) *uiState {
	s := &uiState{
		startedAt:       time.Now(),
		localProxy:      plugin,
		localListenAddr: listenAddr,
		proxies:         cfg.Proxies,
		ipRewrites:      append(ipRewriteList(nil), ipRewrites...),
		admin:           cfg,
		serviceMode:     serviceMode,
		logs:            logs,
	}
	if u, err := url.Parse(server); err == nil {
		s.serverHost = u.Hostname()
		s.serverPort = u.Port()
	}
	if p, err := process.NewProcess(int32(os.Getpid())); err == nil {
		s.proc = p
	}
	return s
}

func (s *uiState) info() uiInfoResp {
	specs := make([]uiProxySpec, 0, len(s.proxies))
	for _, p := range s.proxies {
		specs = append(specs, uiProxySpec{
			Name:            p.Name,
			Type:            p.Type,
			LocalPort:       p.LocalPort,
			RemotePort:      p.RemotePort,
			RequestedRandom: p.RemotePort == 0,
		})
	}
	rules := make([]uiIPRewrite, 0, len(s.ipRewrites))
	for _, r := range s.ipRewrites {
		rules = append(rules, uiIPRewrite{From: r.From, To: r.To, ToPort: r.ToPort})
	}
	return uiInfoResp{
		Version:     ver.AppVersion,
		FrpVersion:  version.Full(),
		GoVersion:   runtime.Version(),
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		Hostname:    hostname(),
		StartedAt:   s.startedAt.Format(time.RFC3339),
		Uptime:      int64(time.Since(s.startedAt).Seconds()),
		ServiceMode: s.serviceMode,
		Server:      uiServerInfo{Host: s.serverHost, Port: s.serverPort},
		LocalProxy:  s.localProxyInfo(),
		Proxies:     specs,
		IPRewrites:  rules,
		Admin: uiAdminInfo{
			Addr:    "127.0.0.1",
			Port:    s.admin.AdminPort,
			User:    s.admin.AdminUser,
			HasAuth: s.admin.AdminUser != "" || s.admin.AdminPass != "",
		},
	}
}

func (s *uiState) localProxyInfo() uiLocalProxy {
	info := uiLocalProxy{Enabled: s.localProxy != nil}
	if s.localProxy == nil {
		return info
	}
	info.Type = s.localProxy.Type
	info.ListenAddr = s.localListenAddr
	if info.ListenAddr == "" && s.localProxy.Port > 0 {
		info.ListenAddr = s.localProxy.listenAddr()
	}
	info.Username = s.localProxy.Username
	info.HasAuth = s.localProxy.Username != "" || s.localProxy.Password != ""
	return info
}

func (s *uiState) processInfo() uiProcessInfo {
	info := uiProcessInfo{
		Goroutines: runtime.NumGoroutine(),
		PID:        os.Getpid(),
	}
	if s.proc != nil {
		if pct, err := s.proc.CPUPercent(); err == nil {
			info.CPUPercent = pct
		}
		if mi, err := s.proc.MemoryInfo(); err == nil && mi != nil {
			info.MemUsed = mi.RSS
		}
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		info.MemTotal = vm.Total
	}
	return info
}

func (s *uiState) status(svr *client.Service) uiStatusResp {
	resp := uiStatusResp{
		Connected:        svr != nil && svr.IsConnected(),
		StartedAt:        s.startedAt.Format(time.RFC3339),
		Uptime:           int64(time.Since(s.startedAt).Seconds()),
		Process:          s.processInfo(),
		LocalProxy:       s.localProxyInfo(),
		LocalConnections: localConns.snapshot(),
		Proxies:          make([]uiProxyStatus, 0, len(s.proxies)),
	}

	randomByName := make(map[string]bool, len(s.proxies))
	for _, p := range s.proxies {
		if p.RemotePort == 0 {
			randomByName[p.Name] = true
			resp.Summary.RandomTotal++
		}
	}

	statusByName := make(map[string]uiProxyStatus)
	if svr != nil {
		for _, st := range svr.GetAllProxyStatus() {
			if st == nil {
				continue
			}
			item := uiProxyStatus{
				Name:            st.Name,
				Type:            st.Type,
				Status:          st.Phase,
				Err:             st.Err,
				LocalAddr:       st.RemoteAddr,
				RemoteAddr:      st.RemoteAddr,
				Plugin:          st.Cfg.GetBaseConfig().Plugin.Type,
				RequestedRandom: randomByName[st.Name],
			}
			if base := st.Cfg.GetBaseConfig(); base.LocalPort != 0 {
				item.LocalAddr = net.JoinHostPort(base.LocalIP, strconv.Itoa(base.LocalPort))
			}
			statusByName[st.Name] = item
		}
	}

	for _, p := range s.proxies {
		item, ok := statusByName[p.Name]
		if !ok {
			item = uiProxyStatus{
				Name:            p.Name,
				Type:            p.Type,
				Status:          "waiting",
				RequestedRandom: randomByName[p.Name],
			}
			if p.LocalPort > 0 {
				item.LocalAddr = "127.0.0.1:" + strconv.Itoa(p.LocalPort)
			}
		}
		resp.Summary.Total++
		switch item.Status {
		case "running":
			resp.Summary.Running++
		case "error", "failed":
			resp.Summary.Error++
		default:
			resp.Summary.Waiting++
		}
		if item.RequestedRandom && item.RemoteAddr != "" && item.Status == "running" {
			resp.Summary.RandomResolved++
		}
		resp.Proxies = append(resp.Proxies, item)
	}
	return resp
}

func (s *uiState) routes() func(subRouter *mux.Router, helper *httppkg.RouterRegisterHelper, svr *client.Service) {
	return func(subRouter *mux.Router, helper *httppkg.RouterRegisterHelper, svr *client.Service) {
		subRouter.HandleFunc("/api/fost/info", httppkg.MakeHTTPHandlerFunc(func(ctx *httppkg.Context) (any, error) {
			return s.info(), nil
		})).Methods(http.MethodGet)
		subRouter.HandleFunc("/api/fost/status", httppkg.MakeHTTPHandlerFunc(func(ctx *httppkg.Context) (any, error) {
			return s.status(svr), nil
		})).Methods(http.MethodGet)
		subRouter.HandleFunc("/api/fost/logs", httppkg.MakeHTTPHandlerFunc(func(ctx *httppkg.Context) (any, error) {
			tail, _ := strconv.Atoi(ctx.Query("tail"))
			if tail <= 0 {
				tail = 200
			}
			if tail > maxUILogLines {
				tail = maxUILogLines
			}
			return uiLogsResp{Lines: s.logs.Snapshot(tail, ctx.Query("keyword"))}, nil
		})).Methods(http.MethodGet)

		subRouter.PathPrefix("/static/").Handler(
			netpkg.MakeHTTPGzipHandler(http.StripPrefix("/static/", http.FileServer(helper.AssetsFS))),
		).Methods(http.MethodGet)
	}
}

func hostname() string {
	if info, err := host.Info(); err == nil {
		return info.Hostname
	}
	return "na"
}
