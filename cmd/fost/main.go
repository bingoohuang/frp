package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"os/signal"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/bingoohuang/ngg/service/autoload"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"

	"github.com/fatedier/frp/cmd/frpc/sub"
	"github.com/fatedier/frp/pkg/policy/security"
	"github.com/fatedier/frp/pkg/util/net/iprewrite"
)

type StringList []string

func (l *StringList) String() string {
	return fmt.Sprintf("%s", *l)
}
func (l *StringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}

var (
	server     string
	proxies    StringList
	localProxy string // -L socks5://Guest:Guest123@:62780 或 @:0
	srv        string // -srv install/uninstall/daemon；合法值由 bootstrapServiceFlag 处理
	ipRewrites ipRewriteList
)

func main() {
	// Windows 服务回调需要等待 Go 包初始化完成，因此必须从 main 启动 daemon。
	bootstrapServiceFlag()
	autoload.Run()

	flag.StringVar(&server, "S", "", "server 配置示例: tcp://xxx.cloud-ip.cc:10070/token=token_123")
	flag.Var(&proxies, "P", "proxy 配置示例: tcp://auto_uuid/portmap=32780:18406 或 portmap=0:0")
	flag.StringVar(&localProxy, "L", "", "本地 socks5，如 socks5://Guest:Guest123@:62780；端口 0 表示随机可用端口")
	flag.StringVar(&srv, "srv", "", "系统服务控制: install (i), uninstall (u), daemon (d); 安装/卸载需 sudo; 亦可用环境变量 SRV")
	ipRewriteUsage := "目标 IP 改写规则(可重复): from=<ip|cidr>,to=<ip>[,toPort=<port>] 或 from:to[:toPort]"
	flag.Var(&ipRewrites, "ipRewrite", ipRewriteUsage+" (-ipRewrites 别名)")
	flag.Var(&ipRewrites, "ipRewrites", ipRewriteUsage)
	flag.Var(&ipRewrites, "ipRewites", ipRewriteUsage+" (-ipRewrites 别名)")
	check := flag.Bool("check", false, "validate parameters without starting or installing")
	flag.Parse()
	if srv != "" {
		log.Fatalf("unknown -srv value %q (want install, uninstall or daemon)", srv)
	}

	plugin, err := parseLocalProxy(localProxy)
	if err != nil {
		log.Fatalf("failed to parse -L: %v", err)
	}
	if *check {
		u, err := url.Parse(server)
		if err != nil {
			log.Fatal(err)
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 || u.Scheme != "tcp" {
			log.Fatal("server must use tcp://host:port/token=xxx with port 1..65535")
		}
		if plugin != nil && plugin.Port == 0 {
			plugin.Port = 1 // Validate portmap=0 without opening a listener.
		}
		cfg, err := writeTempConfig(server, []string(proxies), plugin)
		if err != nil {
			log.Fatal(err)
		}
		_ = os.Remove(cfg.Path)
		if len(cfg.Proxies) != len(proxies) {
			log.Fatal("one or more -P values are invalid")
		}
		for _, p := range cfg.Proxies {
			if p.Type != "tcp" && p.Type != "udp" {
				log.Fatal("proxy scheme must be tcp or udp")
			}
		}
		log.Print("parameters OK")
		return
	}
	if plugin != nil && plugin.Type == "socks5" {
		ln, err := startSocks5(plugin)
		if err != nil {
			log.Fatalf("failed to start socks5: %v", err)
		}
		defer ln.Close()
		applyListenAddr(plugin, ln)
		log.Printf("socks5 listening on %s (port %d)", ln.Addr().String(), plugin.Port)
	}

	cfg, err := writeTempConfig(server, []string(proxies), plugin)
	if err != nil {
		log.Fatalf("failed to create config file: %v", err)
	}
	log.Printf("created config file: %s", cfg.Path)
	for _, p := range cfg.Proxies {
		if p.RemotePort == 0 {
			log.Printf("frp proxy %s: local %d -> remote (random, waiting for allocation)", p.Name, p.LocalPort)
		} else {
			log.Printf("frp proxy %s: local %d -> remote %d", p.Name, p.LocalPort, p.RemotePort)
		}
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		unsafeFeatures := security.NewUnsafeFeatures(nil)
		if err := sub.RunClient(cfg.Path, unsafeFeatures); err != nil {
			log.Fatalf("failed to run frpc: %v", err)
		}
	}()

	if cfg.AdminPort > 0 {
		go logAllocatedRemotePorts(cfg)
	}

	go func() {
		time.Sleep(time.Second * 1)
		os.Remove(cfg.Path)
	}()

	sig := <-sigCh
	log.Printf("Received signal %v, shutting down...", sig)
	os.Exit(0)
}

// getSystemInfo collects stable system information for proxy naming.
// Format: arch_cpuCores_totalMem_totalDisk_hostname_osName_primaryIPv4
// Available memory/disk, date and random IDs are omitted so the name survives restarts.
func getSystemInfo() string {
	arch := runtime.GOARCH

	cpuCount, err := cpu.Counts(true)
	if err != nil {
		cpuCount = runtime.NumCPU()
	}

	totalMem := "0Gi"
	if memInfo, err := mem.VirtualMemory(); err == nil {
		totalMem = formatBytes(memInfo.Total)
	}

	totalDisk := "0T"
	if diskInfo, err := disk.Usage("/"); err == nil {
		totalDisk = formatBytes(diskInfo.Total)
	}

	hostname := "na"
	osName := "na"
	if info, err := host.Info(); err == nil {
		hostname = sanitizeNamePart(info.Hostname)
		osName = sanitizeNamePart(info.Platform + "_" + info.PlatformVersion)
	}

	return fmt.Sprintf("%s_%dC_%s_%s_%s_%s_%s",
		arch, cpuCount, totalMem, totalDisk, hostname, osName, getPrimaryIPv4())
}

// getPrimaryIPv4 returns the primary outbound IPv4, keeping dotted-quad form
// so the last segment of auto proxy names stays recognizable as an address.
func getPrimaryIPv4() string {
	if ip := outboundIPv4(); ip != "" {
		return ip
	}
	if ip := firstInterfaceIPv4(); ip != "" {
		return ip
	}
	return "na"
}

func outboundIPv4() string {
	conn, err := net.Dial("udp4", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	la, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return ""
	}
	return ipv4String(la.IP)
}

func firstInterfaceIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			if s := ipv4String(ipn.IP); s != "" && !ipn.IP.IsLoopback() {
				return s
			}
		}
	}
	return ""
}

func ipv4String(ip net.IP) string {
	ip4 := ip.To4()
	if ip4 == nil || ip4.IsUnspecified() {
		return ""
	}
	return ip4.String()
}

func formatBytes(bytes uint64) string {
	const (
		GB = 1024 * 1024 * 1024
		TB = 1024 * GB
	)

	if bytes >= TB {
		return fmt.Sprintf("%.1fT", float64(bytes)/float64(TB))
	}
	return fmt.Sprintf("%.0fGi", float64(bytes)/float64(GB))
}

func sanitizeNamePart(s string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	s = re.ReplaceAllString(s, "_")
	return strings.Trim(s, "_")
}

type proxySpec struct {
	Name       string
	Type       string
	LocalPort  int
	RemotePort int // 0 表示由 frps 分配随机端口
}

type frpConfig struct {
	Path      string
	AdminPort int
	AdminUser string
	AdminPass string
	Proxies   []proxySpec
}

func createTempConfigFile(server string, proxies []string, localProxy string) (string, error) {
	plugin, err := parseLocalProxy(localProxy)
	if err != nil {
		return "", err
	}
	cfg, err := writeTempConfig(server, proxies, plugin)
	if err != nil {
		return "", err
	}
	return cfg.Path, nil
}

func writeTempConfig(server string, proxies []string, plugin *localProxyConfig) (*frpConfig, error) {
	if server == "" {
		return nil, fmt.Errorf("server parameter is required")
	}

	u, err := url.Parse(server)
	if err != nil {
		return nil, fmt.Errorf("failed to parse server URL: %w", err)
	}

	serverAddr := u.Hostname()
	serverPort := u.Port()
	token := urlParam(u, "token")

	if serverAddr == "" || serverPort == "" || token == "" {
		return nil, fmt.Errorf("invalid server format, expected: tcp://host:port/token=xxx")
	}

	specs, needAdmin, err := parseProxySpecs(proxies, plugin)
	if err != nil {
		return nil, err
	}
	if _, err := iprewrite.New(ipRewrites); err != nil {
		return nil, err
	}

	var tomlContent strings.Builder
	fmt.Fprintf(&tomlContent, "serverAddr=%q\n", serverAddr)
	fmt.Fprintf(&tomlContent, "serverPort=%s\n", serverPort)
	fmt.Fprintf(&tomlContent, "auth.token=%q\n", token)
	tomlContent.WriteString("\n")

	out := &frpConfig{Proxies: specs}
	if needAdmin {
		adminPort, err := allocateLocalPort()
		if err != nil {
			return nil, fmt.Errorf("allocate frpc admin port: %w", err)
		}
		out.AdminPort = adminPort
		out.AdminUser = "fost"
		out.AdminPass = randomToken()
		fmt.Fprintf(&tomlContent, "webServer.addr=%q\n", "127.0.0.1")
		fmt.Fprintf(&tomlContent, "webServer.port=%d\n", adminPort)
		fmt.Fprintf(&tomlContent, "webServer.user=%q\n", out.AdminUser)
		fmt.Fprintf(&tomlContent, "webServer.password=%q\n", out.AdminPass)
		tomlContent.WriteString("\n")
	}

	// [[ipRewrites]] 必须位于 [[proxies]] 之前，否则会被解析为代理下的子表。
	for _, r := range ipRewrites {
		tomlContent.WriteString("\n[[ipRewrites]]\n")
		fmt.Fprintf(&tomlContent, "from=%q\n", r.From)
		fmt.Fprintf(&tomlContent, "to=%q\n", r.To)
		if r.ToPort != nil {
			fmt.Fprintf(&tomlContent, "toPort=%d\n", *r.ToPort)
		}
	}

	usePlugin := plugin != nil && plugin.Type != "socks5"
	for _, spec := range specs {
		tomlContent.WriteString("\n[[proxies]]\n")
		fmt.Fprintf(&tomlContent, "name=%q\n", spec.Name)
		fmt.Fprintf(&tomlContent, "type=%q\n", spec.Type)
		if plugin != nil && plugin.Host != "" && spec.LocalPort == plugin.Port {
			fmt.Fprintf(&tomlContent, "localIP=%q\n", plugin.Host)
		}
		fmt.Fprintf(&tomlContent, "localPort=%d\n", spec.LocalPort)
		fmt.Fprintf(&tomlContent, "remotePort=%d\n", spec.RemotePort)

		if usePlugin {
			tomlContent.WriteString("\n[proxies.plugin]\n")
			fmt.Fprintf(&tomlContent, "type = %q\n", plugin.Type)
			fmt.Fprintf(&tomlContent, "username = %q\n", plugin.Username)
			fmt.Fprintf(&tomlContent, "password = %q\n", plugin.Password)
		}
	}

	tmpFile, err := os.CreateTemp("", "fost-config-*.toml")
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary config file: %w", err)
	}
	defer tmpFile.Close()

	if _, err := tmpFile.WriteString(tomlContent.String()); err != nil {
		return nil, fmt.Errorf("failed to write config file: %w", err)
	}

	log.Printf("Created temporary config file: %s", tmpFile.Name())
	out.Path = tmpFile.Name()
	return out, nil
}

func parseProxySpecs(proxies []string, plugin *localProxyConfig) ([]proxySpec, bool, error) {
	var specs []proxySpec
	needAdmin := false
	listenPort := 0
	if plugin != nil {
		listenPort = plugin.Port
	}

	for _, proxy := range proxies {
		u, err := url.Parse(proxy)
		if err != nil {
			log.Printf("failed to parse proxy URL %q: %v", proxy, err)
			continue
		}

		name := u.Hostname()
		portmap := urlParam(u, "portmap")
		if portmap == "" {
			log.Printf("portmap parameter is missing in proxy %q", proxy)
			continue
		}

		parts := strings.Split(portmap, ":")
		if len(parts) != 2 {
			log.Printf("invalid portmap format in proxy %q, expected localPort:remotePort", proxy)
			continue
		}

		localPort, err := strconv.Atoi(parts[0])
		if err != nil {
			log.Printf("invalid localPort in proxy %q: %v", proxy, err)
			continue
		}
		if localPort < 0 || localPort > 65535 {
			log.Printf("invalid localPort %d in proxy %q", localPort, proxy)
			continue
		}

		remotePort, err := strconv.Atoi(parts[1])
		if err != nil {
			log.Printf("invalid remotePort in proxy %q: %v", proxy, err)
			continue
		}
		if remotePort < 0 || remotePort > 65535 {
			log.Printf("invalid remotePort %d in proxy %q", remotePort, proxy)
			continue
		}

		if localPort == 0 {
			if listenPort <= 0 {
				log.Printf("portmap localPort 0 in proxy %q requires -L with a listening port", proxy)
				continue
			}
			localPort = listenPort
		}

		if name == "auto_uuid" || name == "auto" {
			name = autoProxyName(localPort)
		}

		if remotePort == 0 {
			needAdmin = true
		}

		specs = append(specs, proxySpec{
			Name:       name,
			Type:       u.Scheme,
			LocalPort:  localPort,
			RemotePort: remotePort,
		})
	}
	return specs, needAdmin, nil
}

func urlParam(u *url.URL, key string) string {
	if v := u.Query().Get(key); v != "" {
		return v
	}
	path := strings.TrimPrefix(u.Path, "/")
	prefix := key + "="
	if strings.HasPrefix(path, prefix) {
		return strings.TrimPrefix(path, prefix)
	}
	return ""
}

func allocateLocalPort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func randomToken() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

func autoProxyName(localPort int) string {
	return fmt.Sprintf("proxy_%d_%s", localPort, getSystemInfo())
}
