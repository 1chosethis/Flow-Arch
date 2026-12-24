package main

import "testing"

func TestDefaultLink(t *testing.T) {
	raw := "Iface Destination Gateway Flags RefCnt Use Metric Mask\nwifi0 00000000 0102 0003 0 0 600 00000000\ntun1 00000000 0000 0003 0 0 40 00000000\neth0 00000000 0000 0003 0 0 1 FFFFFF00\n"
	if got := defaultLink(raw); got != "tun1" {
		t.Fatal(got)
	}
	if len(tunnelIPv4("../../fake")) != 0 {
		t.Fatal("invalid device")
	}
}
