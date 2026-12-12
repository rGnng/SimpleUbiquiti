package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"simpleubiquiti/internal/discovery"
	"simpleubiquiti/internal/server"
	"simpleubiquiti/internal/store"
	"simpleubiquiti/internal/uci"
)

var rpcSchema = map[string]any{
	"overview":                 map[string]any{},
	"register_device":          map[string]any{"mac": "str", "auth_key": "str", "name": "str", "ip": "str"},
	"adopt_device":             map[string]any{"mac": "str"},
	"provision_device":         map[string]any{"mac": "str", "channel_2g": 0, "channel_5g": 0, "led_enabled": false, "led_color": "str", "led_brightness": 0},
	"preview_cfg":              map[string]any{"mac": "str"},
	"device_command":           map[string]any{"mac": "str", "action": "str", "sta_mac": "str", "firmware_file": "str"},
	"save_wlan":                map[string]any{"id": 0, "ssid": "str", "passphrase": "str", "band": "str", "enabled": true, "hidden": false, "wpa3": false},
	"delete_wlan":              map[string]any{"id": 0},
	"set_client_alias":         map[string]any{"mac": "str", "alias": "str", "note": "str"},
	"firmware_manual_check":    map[string]any{"model": "str"},
	"firmware_manual_download": map[string]any{"download_url": "str", "sha256": "str"},
}

func main() {
	informAddr := flag.String("inform-addr", "0.0.0.0:8080", "LAN inform listen address")
	informPort := flag.Int("inform-port", 8080, "Inform port advertised to APs")
	rpcAddr := flag.String("rpc-addr", "127.0.0.1:18081", "Loopback-only management RPC address")
	statePath := flag.String("state", "/tmp/simpleubiquiti/state.json", "In-memory tmpfs runtime state path")
	uciPath := flag.String("uci", "/etc/config/simpleubiquiti", "OpenWrt UCI config file path")
	fwDir := flag.String("fw-dir", "/tmp/simpleubiquiti/firmware", "Local firmware cache directory")

	rpcList := flag.Bool("rpc-list", false, "Print OpenWrt rpcd method schema and exit")
	rpcCall := flag.String("rpc-call", "", "Forward an rpcd call from stdin to the local daemon")
	flag.Parse()

	debug.SetMemoryLimit(16 << 20) // Soft cap at 16 MiB RAM

	if *rpcList {
		_ = json.NewEncoder(os.Stdout).Encode(rpcSchema)
		return
	}

	if *rpcCall != "" {
		body, _ := io.ReadAll(os.Stdin)
		if len(bytes.TrimSpace(body)) == 0 {
			body = []byte("{}")
		}
		client := &http.Client{Timeout: 125 * time.Second}
		resp, err := client.Post("http://"+*rpcAddr+"/rpc/"+*rpcCall, "application/json", bytes.NewReader(body))
		if err != nil {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": false, "error": "daemon unreachable: " + err.Error()})
			return
		}
		defer resp.Body.Close()
		_, _ = io.Copy(os.Stdout, resp.Body)
		return
	}

	st, err := store.Open(*statePath)
	if err != nil {
		log.Fatalf("open state failed: %v", err)
	}
	if err := uci.SyncFromUCI(*uciPath, st); err == nil {
		log.Printf("Loaded UCI config from %s", *uciPath)
	}

	disc := discovery.NewListener()
	disc.Start()

	srv := &server.Server{
		Store:       st,
		Discovery:   disc,
		FirmwareDir: *fwDir,
		InformPort:  *informPort,
	}

	sighup := make(chan os.Signal, 1)
	signal.Notify(sighup, syscall.SIGHUP)
	go func() {
		for range sighup {
			if err := uci.SyncFromUCI(*uciPath, st); err != nil {
				log.Printf("UCI reload failed: %v", err)
			} else {
				n := srv.AutoProvisionChanged()
				log.Printf("Reloaded UCI config from %s (auto-provision queued for %d device(s))", *uciPath, n)
			}
		}
	}()

	go func() {
		log.Printf("SimpleUbiquiti loopback RPC listening on %s", *rpcAddr)
		if err := http.ListenAndServe(*rpcAddr, srv.LocalAPIHandler()); err != nil {
			log.Fatalf("rpc server failed: %v", err)
		}
	}()

	log.Printf("SimpleUbiquiti LAN inform listening on %s (zero telemetry)", *informAddr)
	if err := http.ListenAndServe(*informAddr, srv.InformHandler()); err != nil {
		log.Fatalf("inform server failed: %v", err)
	}
	fmt.Println("exited")
}
