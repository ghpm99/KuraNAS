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
		addr, err := netip.ParseAddr(remoteIP)
		if err != nil {
			respondAccessBlocked(c, remoteIP)
			return
		}

		addr = addr.Unmap().WithZone("")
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
