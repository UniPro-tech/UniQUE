package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestOAuthEndpointsRejectNonFormBodies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		path    string
		handler gin.HandlerFunc
	}{
		{"/token", TokenPost},
		{"/revocation", Revocation},
		{"/device_authorization", DeviceAuthorizationGet},
	} {
		t.Run(tc.path, func(t *testing.T) {
			r := gin.New()
			r.POST(tc.path, tc.handler)
			for _, contentType := range []string{"application/bson", "application/json"} {
				request := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader("invalid"))
				request.Header.Set("Content-Type", contentType)
				response := httptest.NewRecorder()
				r.ServeHTTP(response, request)
				if response.Code != http.StatusUnsupportedMediaType {
					t.Fatalf("%s: got %d, want 415", contentType, response.Code)
				}
			}
			request := httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(""))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			r.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("form body: got %d, want 400", response.Code)
			}
		})
	}
}
