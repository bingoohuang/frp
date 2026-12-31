package main

import "testing"

func TestRemotePortFromAddr(t *testing.T) {
	if got := remotePortFromAddr("xxx.cloud-ip.cc:23456"); got != 23456 {
		t.Errorf("got %d", got)
	}
	if got := remotePortFromAddr(":23456"); got != 23456 {
		t.Errorf("got %d for host-empty addr", got)
	}
	if got := remotePortFromAddr("not-a-port"); got != 0 {
		t.Errorf("invalid addr should return 0, got %d", got)
	}
}
