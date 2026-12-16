package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type benchmarkPayload struct {
	ID       int               `json:"id"`
	Name     string            `json:"name"`
	Enabled  bool              `json:"enabled"`
	Tags     []string          `json:"tags"`
	Metadata map[string]string `json:"metadata"`
}

func BenchmarkGinJSONEncode(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	payload := benchmarkPayload{
		ID: 42, Name: "go-template", Enabled: true,
		Tags:     []string{"api", "template", "benchmark"},
		Metadata: map[string]string{"runtime": "go", "router": "gin"},
	}
	router := gin.New()
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, payload)
	})
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			b.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
		}
	}
}

func BenchmarkGinJSONDecode(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	const body = `{"id":42,"name":"go-template","enabled":true,"tags":["api","template","benchmark"],"metadata":{"runtime":"go","router":"gin"}}`
	router := gin.New()
	router.POST("/", func(c *gin.Context) {
		var payload benchmarkPayload
		if err := c.ShouldBindJSON(&payload); err != nil {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusNoContent)
	})

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusNoContent {
			b.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
		}
	}
}
