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
	"strings"
	"time"

	webview "github.com/webview/webview_go"
)

const defaultBase = "http://127.0.0.1:7520"

// Injected so Cmd/Ctrl+A/C/V/X work inside WKWebView (no native Edit menu).
const clipboardBridgeJS = `
(function () {
  function isEditable(el) {
    if (!el) return false;
    var tag = (el.tagName || "").toUpperCase();
    if (tag === "TEXTAREA") return true;
    if (tag === "INPUT") {
      var type = (el.type || "text").toLowerCase();
      return type === "text" || type === "search" || type === "url" ||
        type === "tel" || type === "password" || type === "email" || type === "";
    }
    return !!el.isContentEditable;
  }

  function setNativeValue(el, value) {
    var proto = el.tagName === "TEXTAREA"
      ? window.HTMLTextAreaElement.prototype
      : window.HTMLInputElement.prototype;
    var desc = Object.getOwnPropertyDescriptor(proto, "value");
    if (desc && desc.set) desc.set.call(el, value);
    else el.value = value;
    el.dispatchEvent(new Event("input", { bubbles: true }));
    el.dispatchEvent(new Event("change", { bubbles: true }));
  }

  function selectionRange(el) {
    var start = typeof el.selectionStart === "number" ? el.selectionStart : 0;
    var end = typeof el.selectionEnd === "number" ? el.selectionEnd : 0;
    return { start: start, end: end };
  }

  function selectAll(el) {
    var len = String(el.value || "").length;
    try {
      if (typeof el.select === "function") el.select();
      if (typeof el.setSelectionRange === "function") el.setSelectionRange(0, len);
    } catch (_) {}
  }

  function matchKey(e, letter) {
    var key = e.key || "";
    var code = e.code || "";
    return key === letter || key === letter.toUpperCase() || code === "Key" + letter.toUpperCase();
  }

  async function readClip() {
    if (typeof window.nativeReadClipboard === "function") {
      return await window.nativeReadClipboard();
    }
    if (navigator.clipboard && navigator.clipboard.readText) {
      return await navigator.clipboard.readText();
    }
    return "";
  }

  async function writeClip(text) {
    if (typeof window.nativeWriteClipboard === "function") {
      await window.nativeWriteClipboard(String(text || ""));
      return;
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      await navigator.clipboard.writeText(String(text || ""));
    }
  }

  window.workbenchPasteClipboard = async function (target) {
    var el = target || document.activeElement;
    var text = await readClip();
    if (!isEditable(el)) return text || "";
    var range = selectionRange(el);
    var val = el.value || "";
    setNativeValue(el, val.slice(0, range.start) + (text || "") + val.slice(range.end));
    var pos = range.start + String(text || "").length;
    try {
      el.selectionStart = el.selectionEnd = pos;
    } catch (_) {}
    el.focus();
    return text || "";
  };

  document.addEventListener(
    "keydown",
    async function (e) {
      var meta = e.metaKey || e.ctrlKey;
      if (!meta || e.altKey) return;
      var el = document.activeElement;
      if (!isEditable(el)) return;

      if (matchKey(e, "a") && !e.shiftKey) {
        e.preventDefault();
        e.stopPropagation();
        selectAll(el);
        return;
      }
      if (matchKey(e, "v")) {
        e.preventDefault();
        e.stopPropagation();
        await window.workbenchPasteClipboard(el);
        return;
      }
      if (matchKey(e, "c") || matchKey(e, "x")) {
        var range = selectionRange(el);
        if (range.end <= range.start) return;
        var selected = String(el.value || "").slice(range.start, range.end);
        e.preventDefault();
        e.stopPropagation();
        await writeClip(selected);
        if (matchKey(e, "x")) {
          var val = el.value || "";
          setNativeValue(el, val.slice(0, range.start) + val.slice(range.end));
          try {
            el.selectionStart = el.selectionEnd = range.start;
          } catch (_) {}
        }
      }
    },
    true
  );
})();
`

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

	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle("Workbench")
	w.SetSize(1280, 840, webview.HintNone)
	applyAppIcon(w)

	_ = w.Bind("nativeReadClipboard", func() string {
		s, err := readClipboard()
		if err != nil {
			return ""
		}
		return s
	})
	_ = w.Bind("nativeWriteClipboard", func(text string) {
		_ = writeClipboard(text)
	})
	_ = w.Bind("nativeOpenURL", func(url string) {
		_ = openExternal(url)
	})
	w.Init(clipboardBridgeJS)

	w.Navigate(base + "/")
	w.Run()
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
		filepath.Join("..", "server", "tmp", "workbench-server"),
		filepath.Join("server", "tmp", "workbench-server"),
		"workbench-server",
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append([]string{
			filepath.Join(dir, "..", "..", "server", "tmp", "workbench-server"),
			filepath.Join(dir, "..", "server", "tmp", "workbench-server"),
			filepath.Join(dir, "workbench-server"),
		}, candidates...)
	}
	wd, _ := os.Getwd()
	candidates = append([]string{
		filepath.Join(wd, "..", "..", "server", "tmp", "workbench-server"),
		filepath.Join(wd, "..", "server", "tmp", "workbench-server"),
	}, candidates...)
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
	cmd.Stdout = nil
	cmd.Stderr = nil
	if dir := filepath.Dir(bin); dir != "." && dir != "" {
		cmd.Dir = dir
		if filepath.Base(dir) == "tmp" {
			cmd.Dir = filepath.Dir(dir)
		}
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", bin, err)
	}
	deadline := time.Now().Add(20 * time.Second)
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

func captureClipboard(base string) error {
	raw, err := readClipboard()
	if err != nil {
		return err
	}
	if raw == "" {
		return fmt.Errorf("clipboard empty")
	}
	body, _ := json.Marshal(map[string]string{"raw": raw})
	req, err := http.NewRequest(http.MethodPost, base+"/api/favorites/capture", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if jwt := env("WORKBENCH_JWT", ""); jwt != "" {
		req.Header.Set("Authorization", "Bearer "+jwt)
	}
	if tok := machineToken(); tok != "" {
		req.Header.Set("X-Workbench-Token", tok)
	}
	if req.Header.Get("Authorization") == "" && req.Header.Get("X-Workbench-Token") == "" {
		return fmt.Errorf("missing auth: set WORKBENCH_TOKEN (or auth.token in ~/.workbench/config.yaml) or WORKBENCH_JWT")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	fmt.Println(string(b))
	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("unauthorized (check auth.token / WORKBENCH_TOKEN)")
	}
	return nil
}

// machineToken reads WORKBENCH_TOKEN or auth.token from ~/.workbench/config.yaml.
func machineToken() string {
	if t := env("WORKBENCH_TOKEN", ""); t != "" {
		return t
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	data, err := os.ReadFile(filepath.Join(home, ".workbench", "config.yaml"))
	if err != nil {
		return ""
	}
	// Minimal YAML scrape: auth: / token: value
	inAuth := false
	for _, line := range strings.Split(string(data), "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		if strings.HasPrefix(trim, "auth:") {
			inAuth = true
			continue
		}
		if inAuth && !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			inAuth = false
		}
		if !inAuth {
			continue
		}
		if strings.HasPrefix(trim, "token:") {
			v := strings.TrimSpace(strings.TrimPrefix(trim, "token:"))
			v = strings.Trim(v, `"'`)
			return v
		}
	}
	return ""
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

func writeClipboard(text string) error {
	switch runtime.GOOS {
	case "darwin":
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	case "windows":
		cmd := exec.Command("powershell", "-NoProfile", "-Command", "Set-Clipboard -Value $input")
		cmd.Stdin = strings.NewReader(text)
		return cmd.Run()
	default:
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err != nil {
			cmd = exec.Command("xsel", "--clipboard", "--input")
			cmd.Stdin = strings.NewReader(text)
			return cmd.Run()
		}
		return nil
	}
}

func openExternal(url string) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return fmt.Errorf("empty url")
	}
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
