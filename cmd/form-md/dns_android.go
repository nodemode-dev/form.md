//go:build android

package main

import (
	"context"
	"net"
	"os"
	"strings"
	"sync/atomic"
)

func init() {
	var servers []string
	for _, s := range strings.Split(os.Getenv("FORMMD_DNS"), ",") {
		if ip := net.ParseIP(strings.Trim(strings.TrimSpace(s), "[]")); ip != nil {
			servers = append(servers, net.JoinHostPort(ip.String(), "53"))
		}
	}
	if len(servers) == 0 {
		return
	}
	var turn atomic.Uint32
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, network, servers[int(turn.Add(1))%len(servers)])
		},
	}
}
