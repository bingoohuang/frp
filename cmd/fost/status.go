package main

import (
	"context"
	"log"
	"net"
	"strconv"
	"time"

	frpcsdk "github.com/fatedier/frp/pkg/sdk/client"
)

func logAllocatedRemotePorts(cfg *frpConfig) {
	if cfg == nil || cfg.AdminPort <= 0 {
		return
	}
	want := 0
	for _, p := range cfg.Proxies {
		if p.RemotePort == 0 {
			want++
		}
	}
	if want == 0 {
		return
	}

	client := frpcsdk.New("127.0.0.1", cfg.AdminPort)
	if cfg.AdminUser != "" || cfg.AdminPass != "" {
		client.SetAuth(cfg.AdminUser, cfg.AdminPass)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	logged := make(map[string]bool)
	for {
		select {
		case <-ctx.Done():
			if len(logged) < want {
				log.Printf("timeout waiting for frp remote ports (%d/%d reported)", len(logged), want)
			}
			return
		case <-ticker.C:
			all, err := client.GetAllProxyStatus(ctx)
			if err != nil {
				continue
			}
			for _, list := range all {
				for _, ps := range list {
					if logged[ps.Name] || ps.Status != "running" || ps.RemoteAddr == "" {
						continue
					}
					requestedRandom := false
					for _, p := range cfg.Proxies {
						if p.Name == ps.Name && p.RemotePort == 0 {
							requestedRandom = true
							break
						}
					}
					if !requestedRandom {
						continue
					}
					port := remotePortFromAddr(ps.RemoteAddr)
					if port > 0 {
						log.Printf("frp remote listening on %s (port %d) for proxy %s", ps.RemoteAddr, port, ps.Name)
					} else {
						log.Printf("frp remote listening on %s for proxy %s", ps.RemoteAddr, ps.Name)
					}
					logged[ps.Name] = true
				}
			}
			if len(logged) >= want {
				return
			}
		}
	}
}

func remotePortFromAddr(addr string) int {
	_, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return 0
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0
	}
	return port
}
