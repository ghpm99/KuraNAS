package accesscontrol

import (
	"net/netip"

	"github.com/gin-gonic/gin"
)

// NewMiddleware blocks every request whose origin IP is neither loopback nor
// covered by an enabled whitelist entry. It must be registered on the engine
// before any route (API, assets, SPA, Swagger).
//
// The decision uses c.RemoteIP() — the IP of the actual TCP connection — and
// never proxy headers, so a forged X-Forwarded-For/X-Real-IP cannot bypass the
// whitelist (the app also calls SetTrustedProxies(nil) at boot). Loopback
// always passes: the owner can never lock themselves out on the server itself.
func NewMiddleware(service ServiceInterface) gin.HandlerFunc {
	return func(c *gin.Context) {
		remoteIP := c.RemoteIP()
		addr, err := normalizedConnectionAddr(remoteIP)
		if err != nil {
			respondAccessBlocked(c, remoteIP)
			return
		}

		if addr.IsLoopback() {
			c.Next()
			return
		}

		if service != nil && service.IsAllowed(addr) {
			c.Next()
			return
		}

		respondAccessBlocked(c, addr.String())
	}
}

// normalizedConnectionAddr parses a connection IP and strips the IPv4-mapping
// and the scope id, so the middleware and client-ip report evaluate the same
// address.
func normalizedConnectionAddr(remoteIP string) (netip.Addr, error) {
	addr, err := netip.ParseAddr(remoteIP)
	if err != nil {
		return netip.Addr{}, err
	}
	return addr.Unmap().WithZone(""), nil
}
