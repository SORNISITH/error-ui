package errorui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestScale(t *testing.T) {
	for scale, want := range map[float64]string{0: "font-size:150%", 1: "font-size:100%"} {
		r := gin.New()
		if err := New(Config{Router: r, Scale: scale}).Init(); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/nope", nil))
		if w.Code != 404 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("scale %g: missing %s", scale, want)
		}
	}
	if New(Config{Router: gin.New(), Scale: 9}).Init() == nil {
		t.Error("a wrong Scale gives no error")
	}
}
