package main

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

// The localhost fixture never opens an upstream socket. It records the requested DNS name.
func TestRealCurlUsesExplicitSOCKSRoute(t *testing.T) {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	seen := make(chan string, 1)
	go func() {
		c, e := l.Accept()
		if e != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(4 * time.Second))
		header := make([]byte, 2)
		if _, e = io.ReadFull(c, header); e != nil || header[0] != 5 {
			return
		}
		modes := make([]byte, int(header[1]))
		if _, e = io.ReadFull(c, modes); e != nil {
			return
		}
		if _, e = c.Write([]byte{5, 0}); e != nil {
			return
		}
		request := make([]byte, 5)
		if _, e = io.ReadFull(c, request); e != nil || request[1] != 1 || request[3] != 3 {
			return
		}
		addr := make([]byte, int(request[4])+2)
		if _, e = io.ReadFull(c, addr); e != nil {
			return
		}
		if binary.BigEndian.Uint16(addr[len(addr)-2:]) != 443 {
			return
		}
		seen <- string(addr[:len(addr)-2])
		c.Write([]byte{5, 5, 0, 1, 0, 0, 0, 0, 0, 0})
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r := runProbe(ctx, endpoint{"example.org", "https://example.org/", 0}, "", "socks5://"+l.Addr().String(), false)
	if r.Code == 0 || r.HTTP != 0 {
		t.Fatal(r)
	}
	select {
	case s := <-seen:
		if s != "example.org" {
			t.Fatal(s)
		}
	case <-ctx.Done():
		t.Fatal("request never reached loopback proxy")
	}
}
