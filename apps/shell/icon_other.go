//go:build !darwin && !windows && !linux

package main

import webview "github.com/webview/webview_go"

func applyAppIcon(_ webview.WebView) {}
