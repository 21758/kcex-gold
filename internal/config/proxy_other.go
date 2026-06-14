//go:build !windows

package config

func detectWindowsProxySetting() string {
	return ""
}
