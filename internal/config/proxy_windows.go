//go:build windows

package config

import (
	"os/exec"
	"strings"
)

func detectWindowsProxySetting() string {
	script := `[System.Net.WebRequest]::DefaultWebProxy.GetProxy('https://api.mexc.com').AbsoluteUri`
	out, err := exec.Command("powershell", "-NoProfile", "-Command", script).Output()
	if err != nil {
		return ""
	}
	proxy := strings.TrimSpace(string(out))
	if proxy == "" || strings.EqualFold(proxy, "https://api.mexc.com/") {
		return ""
	}
	return normalizeProxyURL(proxy)
}
