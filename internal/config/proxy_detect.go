package config

import (
	"net"
	"time"
)

func detectSystemProxy() string {
	if proxy := detectListeningLocalProxy(); proxy != "" {
		return proxy
	}
	return detectWindowsProxySetting()
}

func detectListeningLocalProxy() string {
	ports := []string{"7897", "7890", "10809", "8080", "1080"}
	for _, port := range ports {
		conn, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 300*time.Millisecond)
		if err != nil {
			continue
		}
		_ = conn.Close()
		return normalizeProxyURL("127.0.0.1:" + port)
	}
	return ""
}
