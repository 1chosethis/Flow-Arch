package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

var ifName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]{0,14}$")

func tunnelIPv4(name string) []string {
	if !ifName.MatchString(name) {
		return nil
	}
	if _, e := os.Stat(filepath.Join("/sys/class/net", name, "tun_flags")); e != nil {
		return nil
	}
	n, e := net.InterfaceByName(name)
	if e != nil || n.Flags&net.FlagUp == 0 || n.Flags&net.FlagLoopback != 0 {
		return nil
	}
	ips, e := n.Addrs()
	if e != nil {
		return nil
	}
	var out []string
	for _, n := range ips {
		ip, _, e := net.ParseCIDR(n.String())
		if e == nil && ip.To4() != nil {
			out = append(out, ip.String())
		}
	}
	return out
}
func listTunnels() []string {
	out := []string{}
	nets, _ := net.Interfaces()
	for _, n := range nets {
		if len(tunnelIPv4(n.Name)) > 0 {
			out = append(out, n.Name)
		}
	}
	return out
}
func defaultLink(raw string) string {
	var metric int
	best := ""
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 8 || f[1] != "00000000" || f[7] != "00000000" || !ifName.MatchString(f[0]) {
			continue
		}
		n, e := strconv.Atoi(f[6])
		if e != nil || n < 0 {
			continue
		}
		if best == "" || n < metric {
			best = f[0]
			metric = n
		}
	}
	return best
}

type tunnelSample struct {
	Name      string
	Result    probeResult
	Confirmed bool
}

func tunnelAudit(ctx context.Context, iface string, ips []string) []tunnelSample {
	targets := []endpoint{suite[0], suite[3]}
	v := make([]tunnelSample, 2)
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Go(func() {
			args := curlArgs(t, "", "", false)
			args = append([]string{"-q", "--interface", "if!" + iface}, args[1:]...)
			r := curlProbe(ctx, args)
			ok := false
			for _, ip := range ips {
				if ip == r.Local {
					ok = true
				}
			}
			v[i] = tunnelSample{t.Name, r, ok && r.pass(t)}
		})
	}
	wg.Wait()
	return v
}
