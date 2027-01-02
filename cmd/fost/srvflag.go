package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

const (
	srvEnvKey         = "SRV"
	serviceModeEnvKey = "FOST_SERVICE_MODE"
)

var srvCanonical = map[string]string{
	"install":   "install",
	"i":         "install",
	"uninstall": "uninstall",
	"u":         "uninstall",
	"daemon":    "daemon",
	"d":         "daemon",
}

// bootstrapServiceFlag 将 -srv 参数转换为 SRV 环境变量并重新执行自身。
// autoload 在包初始化阶段读取 SRV，而 Go 按导入路径字典序初始化包，
// autoload(github.com/bingoohuang/...) 总是先于本包执行，因此不能在当前进程直接设置环境变量。
func bootstrapServiceFlag() {
	filtered, srv := extractSrvArg(os.Args[1:])
	if srv == "" {
		return // 没有 -srv；若设置了 SRV 环境变量，autoload 已自行处理
	}
	canonical, ok := srvCanonical[srv]
	if !ok {
		return // 未知值保留给 flag.Parse 报错
	}
	if canonical != "daemon" {
		exitIfNotRoot(os.Args)
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to locate executable: %v\n", err)
		os.Exit(1)
	}
	cmd := exec.Command(exe, filtered...)
	cmd.Env = withEnv(os.Environ(), srvEnvKey, canonical)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		os.Exit(exitErr.ExitCode())
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to re-exec for -srv %s: %v\n", canonical, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func withEnv(environ []string, key, value string) []string {
	out := make([]string, 0, len(environ)+1)
	for _, env := range environ {
		if k, _, _ := strings.Cut(env, "="); !strings.EqualFold(k, key) {
			out = append(out, env)
		}
	}
	return append(out, key+"="+value)
}

func exitIfNotRoot(args []string) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		return
	}
	fmt.Fprint(os.Stderr, sudoHint(args))
	os.Exit(1)
}

func sudoHint(args []string) string {
	var b strings.Builder
	b.WriteString("安装/卸载系统服务需要 root 权限，请使用 sudo 执行:\n\n  sudo")
	for _, a := range args {
		b.WriteByte(' ')
		b.WriteString(shellQuote(a))
	}
	b.WriteString("\n\n")
	return b.String()
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n'\"\\$&|;<>()*?[]{}~`") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func extractSrvArg(args []string) (filtered []string, srv string) {
	filtered = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		_, val, hasVal, ok := splitSrvArg(a)
		if !ok {
			filtered = append(filtered, a)
			continue
		}
		if hasVal {
			srv = val
			continue
		}
		if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
			srv = args[i+1]
			i++
			continue
		}
		// -srv 缺少取值时保留，交给 flag.Parse 报错
		filtered = append(filtered, a)
	}
	return filtered, srv
}

func splitSrvArg(a string) (name, val string, hasVal, ok bool) {
	for _, prefix := range []string{"-srv", "--srv"} {
		if a == prefix {
			return prefix, "", false, true
		}
		if strings.HasPrefix(a, prefix+"=") {
			return prefix, strings.TrimPrefix(a, prefix+"="), true, true
		}
	}
	return "", "", false, false
}
