package main

import (
	"net"
	"os"
	"strings"
	"testing"
)

func TestCreateTempConfigFile_Success(t *testing.T) {
	server := "tcp://xxx.cloud-ip.cc:10070?token=token_123"
	proxies := StringList{"tcp://auto_uuid?portmap=32780:18406"}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	// Verify file exists
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		t.Fatalf("config file was not created: %s", configFile)
	}

	// Read and verify content
	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// Verify server configuration
	if !strings.Contains(contentStr, `serverAddr="xxx.cloud-ip.cc"`) {
		t.Errorf("serverAddr not found or incorrect in config")
	}
	if !strings.Contains(contentStr, "serverPort=10070") {
		t.Errorf("serverPort not found or incorrect in config")
	}
	if !strings.Contains(contentStr, `auth.token="token_123"`) {
		t.Errorf("auth.token not found or incorrect in config")
	}

	// Verify proxy configuration
	if !strings.Contains(contentStr, "[[proxies]]") {
		t.Errorf("proxies section not found in config")
	}
	if !strings.Contains(contentStr, `type="tcp"`) {
		t.Errorf("proxy type not found or incorrect in config")
	}
	if !strings.Contains(contentStr, "localPort=32780") {
		t.Errorf("localPort not found or incorrect in config")
	}
	if !strings.Contains(contentStr, "remotePort=18406") {
		t.Errorf("remotePort not found or incorrect in config")
	}
	if !strings.Contains(contentStr, `name="proxy_`) {
		t.Errorf("proxy name not found or incorrect in config")
	}
}

func TestCreateTempConfigFile_MultipleProxies(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{
		"tcp://auto_uuid?portmap=8080:8081",
		"tcp://auto_uuid?portmap=9090:9091",
	}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// Count proxy sections
	count := strings.Count(contentStr, "[[proxies]]")
	if count != 2 {
		t.Errorf("expected 2 proxy sections, got %d", count)
	}

	// Verify both port mappings exist
	if !strings.Contains(contentStr, "localPort=8080") {
		t.Errorf("first proxy localPort not found")
	}
	if !strings.Contains(contentStr, "remotePort=8081") {
		t.Errorf("first proxy remotePort not found")
	}
	if !strings.Contains(contentStr, "localPort=9090") {
		t.Errorf("second proxy localPort not found")
	}
	if !strings.Contains(contentStr, "remotePort=9091") {
		t.Errorf("second proxy remotePort not found")
	}
}

func TestCreateTempConfigFile_EmptyServer(t *testing.T) {
	server := ""
	proxies := StringList{"tcp://auto_uuid?portmap=32780:18406"}

	_, err := createTempConfigFile(server, proxies, "")
	if err == nil {
		t.Fatal("expected error for empty server, got nil")
	}

	if !strings.Contains(err.Error(), "server parameter is required") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestCreateTempConfigFile_InvalidServerURL(t *testing.T) {
	server := "://invalid-url"
	proxies := StringList{"tcp://auto_uuid?portmap=32780:18406"}

	_, err := createTempConfigFile(server, proxies, "")
	if err == nil {
		t.Fatal("expected error for invalid server URL, got nil")
	}
}

func TestCreateTempConfigFile_MissingToken(t *testing.T) {
	server := "tcp://example.com:9000"
	proxies := StringList{"tcp://auto_uuid/portmap=32780:18406"}

	_, err := createTempConfigFile(server, proxies, "")
	if err == nil {
		t.Fatal("expected error for missing token, got nil")
	}

	if !strings.Contains(err.Error(), "invalid server format") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestCreateTempConfigFile_MissingPort(t *testing.T) {
	server := "tcp://example.com/token=test_token"
	proxies := StringList{"tcp://auto_uuid/portmap=32780:18406"}

	_, err := createTempConfigFile(server, proxies, "")
	if err == nil {
		t.Fatal("expected error for missing port, got nil")
	}

	if !strings.Contains(err.Error(), "invalid server format") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestCreateTempConfigFile_InvalidProxyPortmap(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{
		"tcp://auto_uuid?portmap=8080", // Missing remote port
	}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	// Read content to verify invalid proxy was skipped
	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// Should not contain any proxy section since the invalid one was skipped
	if strings.Contains(contentStr, "[[proxies]]") {
		t.Errorf("invalid proxy should have been skipped")
	}
}

func TestCreateTempConfigFile_InvalidProxyPort(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{
		"tcp://auto_uuid?portmap=invalid:18406",
	}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	// Read content to verify invalid proxy was skipped
	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// Should not contain any proxy section since the invalid one was skipped
	if strings.Contains(contentStr, "[[proxies]]") {
		t.Errorf("invalid proxy should have been skipped")
	}
}

func TestCreateTempConfigFile_CustomProxyName(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{
		"tcp://custom_name?portmap=8080:8081",
	}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// Verify custom name is used (not auto-generated)
	if !strings.Contains(contentStr, `name="custom_name"`) {
		t.Errorf("custom proxy name not found in config")
	}
}

func TestCreateTempConfigFile_NoProxies(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// Verify server config exists but no proxy sections
	if !strings.Contains(contentStr, `serverAddr="example.com"`) {
		t.Errorf("serverAddr not found in config")
	}
	if strings.Contains(contentStr, "[[proxies]]") {
		t.Errorf("should not contain any proxy sections")
	}
}

func TestCreateTempConfigFile_WithLocalProxy(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{"tcp://auto_uuid?portmap=8080:8081"}
	localProxy := "socks5://Guest:Guest123@:62780"

	configFile, err := createTempConfigFile(server, proxies, localProxy)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	contentStr := string(content)

	// socks5 由本地监听提供，frp 只做 TCP 映射，不再写入 plugin
	if strings.Contains(contentStr, "[proxies.plugin]") {
		t.Errorf("socks5 should be a local listener, not an frp plugin")
	}
	if !strings.Contains(contentStr, "localPort=8080") {
		t.Errorf("localPort from portmap not found")
	}
}

func TestCreateTempConfigFile_PortmapZeroUsesLocalListenPort(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{"tcp://auto_uuid/portmap=0:0"}
	localProxy := "socks5://Guest:Guest123@:62780"

	cfg, err := writeTempConfig(server, proxies, mustParseLocalProxy(t, localProxy))
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(cfg.Path)

	content, err := os.ReadFile(cfg.Path)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}
	contentStr := string(content)

	if !strings.Contains(contentStr, "localPort=62780") {
		t.Errorf("portmap 0 should use -L listen port, got:\n%s", contentStr)
	}
	if !strings.Contains(contentStr, "remotePort=0") {
		t.Errorf("portmap remote 0 should be kept as remotePort=0, got:\n%s", contentStr)
	}
	if !strings.Contains(contentStr, "webServer.port=") {
		t.Errorf("random remote port should enable webServer to query allocated port")
	}
	if cfg.AdminPort <= 0 {
		t.Errorf("admin port should be allocated when remotePort=0")
	}
	name := proxyNameFromTOML(contentStr)
	if !strings.HasPrefix(name, "proxy_62780_") {
		t.Errorf("auto_uuid should include local listen port, got %q", name)
	}
}

func TestCreateTempConfigFile_PathStyleServerAndPortmap(t *testing.T) {
	server := "tcp://example.com:9000/token=test_token"
	proxies := StringList{"tcp://custom_name/portmap=8080:8081"}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}
	contentStr := string(content)
	if !strings.Contains(contentStr, `auth.token="test_token"`) {
		t.Errorf("path-style token not parsed")
	}
	if !strings.Contains(contentStr, "localPort=8080") || !strings.Contains(contentStr, "remotePort=8081") {
		t.Errorf("path-style portmap not parsed: %s", contentStr)
	}
}

func TestCreateTempConfigFile_PortmapZeroWithoutLocalProxySkipped(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{"tcp://auto_uuid?portmap=0:0"}

	configFile, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	defer os.Remove(configFile)

	content, err := os.ReadFile(configFile)
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}
	if strings.Contains(string(content), "[[proxies]]") {
		t.Errorf("portmap 0:0 without -L should skip the proxy")
	}
}

func TestAutoProxyName_StableAcrossCalls(t *testing.T) {
	n1 := autoProxyName(62780)
	n2 := autoProxyName(62780)
	if n1 != n2 {
		t.Errorf("auto proxy name should be stable across calls: %q vs %q", n1, n2)
	}
	if !strings.HasPrefix(n1, "proxy_62780_") {
		t.Errorf("auto proxy name should include local listen port, got %q", n1)
	}

	n3 := autoProxyName(19406)
	if n1 == n3 {
		t.Errorf("different local ports should produce different names: %q", n1)
	}
}

func TestCreateTempConfigFile_AutoNameStable(t *testing.T) {
	server := "tcp://example.com:9000?token=test_token"
	proxies := StringList{"tcp://auto_uuid?portmap=32780:18406"}

	file1, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	defer os.Remove(file1)
	c1, err := os.ReadFile(file1)
	if err != nil {
		t.Fatalf("read first: %v", err)
	}

	file2, err := createTempConfigFile(server, proxies, "")
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	defer os.Remove(file2)
	c2, err := os.ReadFile(file2)
	if err != nil {
		t.Fatalf("read second: %v", err)
	}

	name1 := proxyNameFromTOML(string(c1))
	name2 := proxyNameFromTOML(string(c2))
	if name1 == "" {
		t.Fatal("proxy name missing in first config")
	}
	if name1 != name2 {
		t.Errorf("proxy name should be stable across restarts: %q vs %q", name1, name2)
	}
}

func TestAutoProxyName_EndsWithIPv4(t *testing.T) {
	name := autoProxyName(52710)
	last := lastNamePart(name)
	if last == "na" {
		t.Logf("no IPv4 available, name=%q", name)
		return
	}
	ip := net.ParseIP(last)
	if ip == nil || ip.To4() == nil {
		t.Errorf("auto proxy name should end with IPv4, got last part %q in %q", last, name)
	}
}

func TestGetPrimaryIPv4_DottedQuad(t *testing.T) {
	got := getPrimaryIPv4()
	if got == "na" {
		t.Log("no IPv4 available")
		return
	}
	ip := net.ParseIP(got)
	if ip == nil || ip.To4() == nil || strings.Contains(got, "_") {
		t.Errorf("primary IP should be dotted-quad IPv4, got %q", got)
	}
}

func TestIPv4String(t *testing.T) {
	if got := ipv4String(net.ParseIP("192.168.1.10")); got != "192.168.1.10" {
		t.Errorf("ipv4: got %q", got)
	}
	if got := ipv4String(net.ParseIP("::1")); got != "" {
		t.Errorf("ipv6 should be empty, got %q", got)
	}
	if got := ipv4String(net.ParseIP("::ffff:10.0.0.1")); got != "10.0.0.1" {
		t.Errorf("mapped ipv4: got %q", got)
	}
}

func lastNamePart(name string) string {
	i := strings.LastIndex(name, "_")
	if i < 0 || i+1 >= len(name) {
		return name
	}
	return name[i+1:]
}

func proxyNameFromTOML(content string) string {
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "name=") {
			return strings.Trim(strings.TrimPrefix(line, "name="), `"`)
		}
	}
	return ""
}

func mustParseLocalProxy(t *testing.T, raw string) *localProxyConfig {
	t.Helper()
	cfg, err := parseLocalProxy(raw)
	if err != nil {
		t.Fatalf("parseLocalProxy(%q): %v", raw, err)
	}
	return cfg
}
