package main

import (
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed host.py
var host string

//go:embed waybar.py
var pinScript string

const zapRepo = "bol-van/zapret"

var names = map[string][]string{
	"happ":     {"Happ", "happ", "Happ.AppImage", "HappDesktop"},
	"tg":       {"TgWsProxy_linux_amd64", "TgWsProxy", "tg-ws-proxy", "tg-ws-proxy-tray-linux", "tg-ws-proxy-bin"},
	"telegram": {"Telegram", "telegram-desktop", "telegram"},
	"zap":      {"nfqws", "nfqws2", "tpws"},
}

func folders(app string) []string {
	if app == "zap" {
		return nil
	}
	return []string{"/usr/bin", "/usr/local/bin", "/opt/Happ", "/opt/happ", "/opt/TgWsProxy", "/opt/tg-ws-proxy", filepath.Join(home, ".local", "bin")}
}
func processes() (processMap, []connection) {
	p := processMap{}
	owners := map[string]int{}
	entries, _ := os.ReadDir("/proc")
	for _, d := range entries {
		id, err := strconv.Atoi(d.Name())
		if err != nil {
			continue
		}
		base := "/proc/" + d.Name()
		name, _ := os.Readlink(base + "/exe")
		short, _ := os.ReadFile(base + "/comm")
		if name == "" || strings.HasPrefix(filepath.Base(name), "python") {
			name = strings.TrimSpace(string(short))
			if strings.HasPrefix(name, "tg-ws-proxy") {
				name = "tg-ws-proxy"
			}
		}
		p[id] = filepath.Base(name)
		if !is(name, "tg") && !is(name, "telegram") {
			continue
		}
		files, _ := os.ReadDir(base + "/fd")
		for _, f := range files {
			if link, e := os.Readlink(base + "/fd/" + f.Name()); e == nil && strings.HasPrefix(link, "socket:[") {
				owners[link] = id
			}
		}
	}
	raw, _ := os.ReadFile("/proc/net/tcp")
	return p, parseTCP(string(raw), owners)
}
func parseTCP(raw string, owners map[string]int) []connection {
	var out []connection
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 10 || len(f[1]) != 13 || len(f[2]) != 13 {
			continue
		}
		listen := f[3] == "0A"
		if listen {
			if f[1][:8] != "0100007F" && f[1][:8] != "00000000" {
				continue
			}
		} else if f[3] != "01" || f[2][:8] != "0100007F" {
			continue
		}
		local, e := strconv.ParseUint(f[1][9:], 16, 16)
		if e != nil {
			continue
		}
		remote, e := strconv.ParseUint(f[2][9:], 16, 16)
		if e != nil {
			continue
		}
		out = append(out, connection{int(local), int(remote), owners["socket:["+f[9]+"]"], listen})
	}
	return out
}
func service(action string) (bool, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if action != "" {
		cmd := exec.CommandContext(ctx, "/usr/bin/systemctl", action, "zapret.service")
		return cmd.Run() == nil, action != "stop"
	}
	data, err := exec.CommandContext(ctx, "/usr/bin/systemctl", "show", "-p", "LoadState", "-p", "ActiveState", "zapret.service").Output()
	if err != nil {
		return false, false
	}
	return strings.Contains(string(data), "LoadState=loaded"), strings.Contains(string(data), "ActiveState=active")
}
func start(cmd *exec.Cmd) error {
	if e := cmd.Start(); e != nil {
		return e
	}
	go cmd.Wait()
	return nil
}
func launch(file string) error     { return start(exec.Command(file)) }
func external(target string) error { return start(exec.Command("/usr/bin/xdg-open", target)) }
func autoFile() string             { return filepath.Join(cfg, "autostart", "io.github.flow.desktop") }
func autostart() bool {
	b, _ := os.ReadFile(autoFile())
	return strings.Contains(string(b), "Exec=/usr/bin/flow\n")
}
func setAuto(on bool) error {
	if !on {
		return os.Remove(autoFile())
	}
	if e := os.MkdirAll(filepath.Dir(autoFile()), 0700); e != nil {
		return e
	}
	return os.WriteFile(autoFile(), []byte("[Desktop Entry]\nType=Application\nName=Flow\nExec=/usr/bin/flow\nIcon=flow\n"), 0600)
}
func waybar(action string) bool {
	return exec.Command("/usr/bin/python3", "-I", "-c", pinScript, action).Run() == nil
}
func run() {
	panel := len(os.Args) > 1 && os.Args[1] == "--panel"
	cmd := exec.Command("/usr/bin/python3", "-I", "-c", host)
	cmd.Stderr = os.Stderr
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if e := cmd.Start(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	doc, _ := json.Marshal([]string{html(panel), strconv.FormatBool(panel)})
	fmt.Fprintln(in, string(doc))
	lines := bufio.NewScanner(out)
	var writes sync.Mutex
	for lines.Scan() {
		var q request
		if json.Unmarshal(lines.Bytes(), &q) != nil || q.Key != key {
			continue
		}
		go func(q request) { b := answer(q); writes.Lock(); defer writes.Unlock(); fmt.Fprintln(in, b) }(q)
	}
	in.Close()
	if cmd.Wait() != nil {
		os.Exit(1)
	}
}
