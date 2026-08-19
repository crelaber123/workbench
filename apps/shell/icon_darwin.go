//go:build darwin

package main

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdint.h>
void workbenchSetAppIconPNG(const void *data, int len);
*/
import "C"
import (
	_ "embed"
	"unsafe"

	webview "github.com/webview/webview_go"
)

//go:embed assets/icon-512.png
var appIconPNG []byte

func applyAppIcon(_ webview.WebView) {
	if len(appIconPNG) == 0 {
		return
	}
	C.workbenchSetAppIconPNG(unsafe.Pointer(&appIconPNG[0]), C.int(len(appIconPNG)))
}
