// logging.go – IP-Adressen fürs Protokoll kürzen.
package util

import (
	"fmt"
	"strings"
)

// MaskIP lässt die letzte Stelle einer IP-Adresse weg („192.168.1.***“).
func MaskIP(ip string) string {
	if ip == "" || ip == "::1" || ip == "127.0.0.1" {
		return ip // Localhost is safe/internal
	}

	if strings.Contains(ip, ".") {
		// IPv4
		parts := strings.Split(ip, ".")
		if len(parts) == 4 {
			return fmt.Sprintf("%s.%s.%s.***", parts[0], parts[1], parts[2])
		}
	} else if strings.Contains(ip, ":") {
		// IPv6
		return "ipv6-masked"
	}

	return "ip-masked"
}
