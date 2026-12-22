package pagination

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParse(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name         string
		query        string
		defaultSize  int
		wantSize     int
		wantPage     int
		expectErr    bool
	}{
		{name: "defaults", query: "", defaultSize: 50, wantSize: 50, wantPage: 1},
		{name: "valid custom", query: "?pageSize=20&page=3", defaultSize: 50, wantSize: 20, wantPage: 3},
		{name: "clamps above max", query: "?pageSize=5000&page=1", defaultSize: 50, wantSize: MaxPageSize, wantPage: 1},
		{name: "rejects zero pageSize", query: "?pageSize=0&page=1", defaultSize: 50, expectErr: true},
		{name: "rejects negative pageSize", query: "?pageSize=-5&page=1", defaultSize: 50, expectErr: true},
		{name: "rejects non-numeric pageSize", query: "?pageSize=abc&page=1", defaultSize: 50, expectErr: true},
		{name: "rejects zero page", query: "?pageSize=10&page=0", defaultSize: 50, expectErr: true},
		{name: "rejects negative page", query: "?pageSize=10&page=-2", defaultSize: 50, expectErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", "/items"+tc.query, nil)

			size, page, err := Parse(c, tc.defaultSize)
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error, got size=%d page=%d", size, page)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if size != tc.wantSize || page != tc.wantPage {
				t.Fatalf("got (%d, %d), want (%d, %d)", size, page, tc.wantSize, tc.wantPage)
			}
		})
	}
}
