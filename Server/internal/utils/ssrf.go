package utils

import "net"

// IsBlockedIP reports whether an IP address must not be monitored.
//
// SSRF (Server-Side Request Forgery) means tricking our server into calling
// internal addresses such as localhost, a private network or a cloud
// metadata service (169.254.169.254). We block all of those.
func IsBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}
