package rest

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name string
		hops int
		xff  string
		want string
	}{
		{"no proxy: the header is ignored", 0, "1.1.1.1", "192.0.2.1"},
		{"one proxy: its entry, not the forged one", 1, "6.6.6.6, 203.0.113.9", "203.0.113.9"},
		{"two proxies", 2, "6.6.6.6, 203.0.113.9, 10.0.0.1", "203.0.113.9"},
		{"header missing", 1, "", "192.0.2.1"},
		{"not an address", 1, "garbage", "192.0.2.1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/", nil) // RemoteAddr 192.0.2.1
			if tc.xff != "" {
				c.Request.Header.Set("X-Forwarded-For", tc.xff)
			}
			ClientIP(tc.hops)(c)
			if got := clientIP(c); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
