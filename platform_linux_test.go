package main

import "testing"

func TestLinuxTCP(t *testing.T) {
	s := " 0: 0100007F:05A3 00000000:0000 0A 0 0 0 0 0 14\n 1: 0100007F:C000 0100007F:05A3 01 0 0 0 0 0 15\n"
	r := classify(1443, processMap{1: "TgWsProxy", 2: "telegram-desktop"}, parseTCP(s, map[string]int{"socket:[14]": 1, "socket:[15]": 2}))
	if !r.Listening || !r.Connected {
		t.Fatal(r)
	}
}
