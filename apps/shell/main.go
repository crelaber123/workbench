package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const defaultBase = "http://127.0.0.1:7520"

func main() {
	base := env("WORKBENCH_URL", defaultBase)
	serverBin := env("WORKBENCH_SERVER_BIN", "")
	if serverBin == "" {
		serverBin = guessServerBin()
	}

	if len(os.Args) > 1 && os.Args[1] == "capture" {
		if err := captureClipboard(base); err != nil {
			fmt.Fprintf(os.Stderr, "capture failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := ensureServer(base, serverBin); err != nil {
		fmt.Fprintf(os.Stderr, "server not ready: %v\n", err)
		os.Exit(1)
	}
	if err := openBrowser(base + "/"); err != nil {
		fmt.Fprintf(os.Stderr, "open browser: %v\n", err)
	}
	fmt.Println("Workbench opened:", base)
	fmt.Println("Tips: WORKBENCH_URL / WORKBENCH_SERVER_BIN")
	fmt.Println("Capture clipboard: workbench-shell capture")
	fmt.Println("Tray/global hotkeys: use OS shortcuts to call `workbench-shell capture`, or install Wails UI later.")
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func guessServerBin() string {
	candidates := []string{
		filepath.Join("..", "..", "server", "tmp", "workbench-server"),
		filepath.Join("server", "tmp", "workbench-server"),
		"workbench-server",
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append([]string{
			filepath.Join(dir, "..", "server", "tmp", "workbench-server"),
			filepath.Join(dir, "workbench-server"),
		}, candidates...)
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return "workbench-server"
}

func ensureServer(base, bin string) error {
	if healthy(base) {
		return nil
	}
	cmd := exec.Command(bin)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if dir := filepath.Dir(bin); dir != "." && dir != "" {
		cmd.Dir = dir
		// config.yaml lives in server/
		if filepath.Base(dir) == "tmp" {
			cmd.Dir = filepath.Dir(dir)
		}
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", bin, err)
	}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if healthy(base) {
			return nil
		}
		time.Sleep(300 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for %s/health", base)
}

func healthy(base string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(base + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func captureClipboard(base string) error {
	raw, err := readClipboard()
	if err != nil {
		return err
	}
	if raw == "" {
		return fmt.Errorf("clipboard empty")
	}
	body, _ := json.Marshal(map[string]string{"raw": raw})
	resp, err := http.Post(base+"/api/favorites/capture", "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(string(b))
	return nil
}

func readClipboard() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("pbpaste").Output()
		return string(out), err
	case "windows":
		out, err := exec.Command("powershell", "-NoProfile", "-Command", "Get-Clipboard").Output()
		return string(out), err
	default:
		out, err := exec.Command("xclip", "-selection", "clipboard", "-o").Output()
		if err != nil {
			out, err = exec.Command("xsel", "--clipboard", "--output").Output()
		}
		return string(out), err
	}
}
