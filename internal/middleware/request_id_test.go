package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		incomingID string
		wantSameID bool
	}{
		{
			name:       "preserves UUID",
			incomingID: "123e4567-e89b-12d3-a456-426614174000",
			wantSameID: true,
		},
		{
			name:       "replaces non-UUID",
			incomingID: "not-a-uuid",
		},
		{
			name: "generates UUID when missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(RequestID)
			router.GET("/", func(ginCtx *gin.Context) {
				ginCtx.String(http.StatusOK, GetRequestID(ginCtx.Request.Context()))
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.incomingID != "" {
				req.Header.Set("X-Request-ID", tt.incomingID)
			}
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			gotID := recorder.Header().Get("X-Request-ID")
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}
			parsedID, err := uuid.Parse(gotID)
			if err != nil || parsedID.String() != gotID {
				t.Fatalf("X-Request-ID = %q, want canonical UUID", gotID)
			}
			if tt.wantSameID && gotID != tt.incomingID {
				t.Fatalf("X-Request-ID = %q, want incoming UUID %q", gotID, tt.incomingID)
			}
			if !tt.wantSameID && tt.incomingID != "" && gotID == tt.incomingID {
				t.Fatalf("X-Request-ID reused invalid incoming value %q", gotID)
			}
			if bodyID := recorder.Body.String(); bodyID != gotID {
				t.Fatalf("context request ID = %q, response header = %q", bodyID, gotID)
			}
			if !tt.wantSameID && parsedID.Version() != 4 {
				t.Fatalf("generated UUID = %q, want UUID v4", gotID)
			}
		})
	}
}
