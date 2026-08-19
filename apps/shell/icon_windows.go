//go:build windows

package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	webview "github.com/webview/webview_go"
)

//go:embed assets/icon.ico
var appIconICO []byte

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procLoadImageW       = user32.NewProc("LoadImageW")
	procSendMessageW     = user32.NewProc("SendMessageW")
	procDestroyIcon      = user32.NewProc("DestroyIcon")
	procSetClassLongPtrW = user32.NewProc("SetClassLongPtrW")
)

const (
	imageIcon      = 1
	lrLoadFromFile = 0x0010
	lrDefaultSize  = 0x0040
	wmSetIcon      = 0x0080
	iconSmall      = 0
	iconBig        = 1
	gclpHIcon      = -14
	gclpHIconSm    = -34
)

func applyAppIcon(w webview.WebView) {
	if len(appIconICO) == 0 {
		return
	}
	tmp := filepath.Join(os.TempDir(), "workbench-app-icon.ico")
	if err := os.WriteFile(tmp, appIconICO, 0o644); err != nil {
		return
	}
	pathPtr, err := syscall.UTF16PtrFromString(tmp)
	if err != nil {
		return
	}
	big, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(pathPtr)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
	small, _, _ := procLoadImageW.Call(0, uintptr(unsafe.Pointer(pathPtr)), imageIcon, 16, 16, lrLoadFromFile)
	hwnd := uintptr(w.Window())
	if hwnd == 0 {
		return
	}
	if big != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconBig, big)
		procSetClassLongPtrW.Call(hwnd, uintptr(gclpHIcon), big)
	}
	if small != 0 {
		procSendMessageW.Call(hwnd, wmSetIcon, iconSmall, small)
		procSetClassLongPtrW.Call(hwnd, uintptr(gclpHIconSm), small)
	}
}
