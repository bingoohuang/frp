package main

import (
	"reflect"
	"testing"
)

func TestSudoHint(t *testing.T) {
	got := sudoHint([]string{"./fost", "-srv", "install", "-S", "tcp://x"})
	want := "安装/卸载系统服务需要 root 权限，请使用 sudo 执行:\n\n  sudo ./fost -srv install -S tcp://x\n\n"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestShellQuote(t *testing.T) {
	if got := shellQuote("tcp://x"); got != "tcp://x" {
		t.Errorf("plain: got %q", got)
	}
	if got := shellQuote("a b"); got != "'a b'" {
		t.Errorf("space: got %q", got)
	}
	if got := shellQuote("a'b"); got != `'a'"'"'b'` {
		t.Errorf("quote: got %q", got)
	}
}

func TestExtractSrvArg(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		wantFiltered []string
		wantSrv      string
	}{
		{
			name:         "equals form",
			args:         []string{"-srv=install", "-S", "tcp://x"},
			wantFiltered: []string{"-S", "tcp://x"},
			wantSrv:      "install",
		},
		{
			name:         "separate form",
			args:         []string{"-srv", "uninstall", "-P", "tcp://y"},
			wantFiltered: []string{"-P", "tcp://y"},
			wantSrv:      "uninstall",
		},
		{
			name:         "long equals form",
			args:         []string{"--srv=daemon"},
			wantFiltered: []string{},
			wantSrv:      "daemon",
		},
		{
			name:         "middle of args",
			args:         []string{"-S", "tcp://x", "-srv", "i", "-L", "socks5://u:p@:1"},
			wantFiltered: []string{"-S", "tcp://x", "-L", "socks5://u:p@:1"},
			wantSrv:      "i",
		},
		{
			name:         "missing value kept",
			args:         []string{"-srv", "-S", "tcp://x"},
			wantFiltered: []string{"-srv", "-S", "tcp://x"},
			wantSrv:      "",
		},
		{
			name:         "no srv flag",
			args:         []string{"-S", "tcp://x"},
			wantFiltered: []string{"-S", "tcp://x"},
			wantSrv:      "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotFiltered, gotSrv := extractSrvArg(tt.args)
			if gotSrv != tt.wantSrv {
				t.Errorf("srv = %q, want %q", gotSrv, tt.wantSrv)
			}
			if !reflect.DeepEqual(gotFiltered, tt.wantFiltered) {
				t.Errorf("filtered = %#v, want %#v", gotFiltered, tt.wantFiltered)
			}
		})
	}
}

func TestWithEnv(t *testing.T) {
	got := withEnv([]string{"FOO=1", "SRV=old", "BAR=2"}, "SRV", "daemon")
	want := []string{"FOO=1", "BAR=2", "SRV=daemon"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}
