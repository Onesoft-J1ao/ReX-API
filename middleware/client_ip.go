package middleware

import (
	"net"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// cloudflareConnectingIP is the header Cloudflare sets to the visitor address.
// When traffic arrives through a Cloudflare Tunnel the request reaches the app
// from the tunnel's own loopback connection, so Gin's ClientIP sees the origin
// address the tunnel was configured with rather than the visitor.
const cloudflareConnectingIP = "CF-Connecting-IP"

// ResolveClientIP rewrites the request's forwarded-for headers when Cloudflare
// supplied the visitor address, so every later c.ClientIP() call — audit logs,
// registration records, rate-limit buckets — sees the real client.
//
// It only trusts the header when the direct peer is itself a trusted proxy;
// otherwise any caller could spoof its own address.
func ResolveClientIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfIP := strings.TrimSpace(c.GetHeader(cloudflareConnectingIP))
		if cfIP == "" {
			c.Next()
			return
		}
		peer := net.ParseIP(c.RemoteIP())
		if peer == nil || !isTrustedPeer(peer) {
			c.Next()
			return
		}
		if net.ParseIP(cfIP) == nil {
			c.Next()
			return
		}

		// Gin's ClientIP walks X-Forwarded-For from the right, skipping trusted
		// entries. Presenting Cloudflare's address there makes it the first
		// untrusted hop, which is exactly the visitor.
		c.Request.Header.Set("X-Forwarded-For", cfIP)
		c.Request.Header.Set("X-Real-IP", cfIP)
		c.Next()
	}
}

func isTrustedPeer(ip net.IP) bool {
	for _, cidr := range trustedPeerCIDRs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// trustedPeerCIDRs are the peers allowed to speak for the visitor.
//
// Loopback only. The header this gate protects is set by the client, so the
// question is not "is the peer a proxy" but "could the public reach this peer
// directly". A container bridge (172.18.0.1) and the private ranges generally are
// reachable whenever the API is published on the host, which is exactly how this
// deployment runs: nginx on the host forwards to the container over the bridge.
// Trusting the whole private range there let any caller set the header and have
// the gateway believe it — the audit found precisely that, with a spoofed address
// landing in the access log over a direct connection to the origin.
//
// A deployment that terminates a tunnel on a private address instead must opt in
// through CLIENT_IP_TRUSTED_PEERS rather than inheriting the trust.
var trustedPeerCIDRs = func() []*net.IPNet {
	raws := []string{
		"127.0.0.0/8",
		"::1/128",
	}
	if extra := strings.TrimSpace(os.Getenv("CLIENT_IP_TRUSTED_PEERS")); extra != "" {
		for _, part := range strings.Split(extra, ",") {
			raws = append(raws, strings.TrimSpace(part))
		}
	}
	parsed := make([]*net.IPNet, 0, len(raws))
	for _, raw := range raws {
		if raw == "" {
			continue
		}
		if _, block, err := net.ParseCIDR(raw); err == nil {
			parsed = append(parsed, block)
		}
	}
	return parsed
}()
