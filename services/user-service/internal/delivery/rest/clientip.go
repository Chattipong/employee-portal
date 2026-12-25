package rest

import (
	"net"
	"strings"

	"github.com/gin-gonic/gin"
)

const clientIPKey = "clientIP"

// ClientIP works out who is calling. trustedHops is the number of proxies in
// front of the service that each append to X-Forwarded-For (Azure Container
// Apps: 1). Only the entries they appended are believed, counting from the
// right; anything further left was sent by the client and can be forged.
func ClientIP(trustedHops int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if trustedHops > 0 {
			parts := strings.Split(strings.Join(c.Request.Header.Values("X-Forwarded-For"), ","), ",")
			if i := len(parts) - trustedHops; i >= 0 {
				if ip := net.ParseIP(strings.TrimSpace(parts[i])); ip != nil {
					c.Set(clientIPKey, ip.String())
				}
			}
		}
		c.Next()
	}
}

func clientIP(c *gin.Context) string {
	if ip := c.GetString(clientIPKey); ip != "" {
		return ip
	}
	return c.RemoteIP()
}
