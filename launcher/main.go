package main

import (
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"time"
)

//go:embed game.html
var page []byte

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.Exit(1)
	}
	url := fmt.Sprintf("http://%s/", ln.Addr().String())
	var last atomic.Int64
	last.Store(time.Now().Unix() + 60)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		last.Store(time.Now().Unix())
		w.WriteHeader(204)
	})
	go http.Serve(ln, mux)
	open(url)
	for {
		time.Sleep(5 * time.Second)
		if time.Now().Unix()-last.Load() > 120 {
			os.Exit(0)
		}
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func open(url string) {
	pf := os.Getenv("ProgramFiles")
	pf86 := os.Getenv("ProgramFiles(x86)")
	la := os.Getenv("LOCALAPPDATA")
	cands := []string{
		filepath.Join(pf86, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Microsoft\Edge\Application\msedge.exe`),
		filepath.Join(pf, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(pf86, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(la, `Google\Chrome\Application\chrome.exe`),
		filepath.Join(la, `Yandex\YandexBrowser\Application\browser.exe`),
	}
	prof := filepath.Join(os.TempDir(), "ArbuzApocalypseProfile")
	for _, c := range cands {
		if exists(c) {
			cmd := exec.Command(c, "--app="+url, "--start-maximized", "--user-data-dir="+prof, "--no-first-run", "--autoplay-policy=no-user-gesture-required")
			if cmd.Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
