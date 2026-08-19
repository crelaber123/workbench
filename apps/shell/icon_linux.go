//go:build linux

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <stdlib.h>

static void workbench_set_gtk_icon(void *window, const char *path) {
  if (window == NULL || path == NULL) return;
  gtk_window_set_icon_from_file(GTK_WINDOW(window), path, NULL);
}
*/
import "C"
import (
	_ "embed"
	"os"
	"path/filepath"
	"unsafe"

	webview "github.com/webview/webview_go"
)

//go:embed assets/icon-256.png
var appIconPNG []byte

func applyAppIcon(w webview.WebView) {
	if len(appIconPNG) == 0 {
		return
	}
	tmp := filepath.Join(os.TempDir(), "workbench-app-icon.png")
	if err := os.WriteFile(tmp, appIconPNG, 0o644); err != nil {
		return
	}
	cpath := C.CString(tmp)
	defer C.free(unsafe.Pointer(cpath))
	C.workbench_set_gtk_icon(w.Window(), cpath)
}
