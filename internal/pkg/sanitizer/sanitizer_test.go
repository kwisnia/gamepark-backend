package sanitizer

import (
	"strings"
	"sync"
	"testing"
)

func TestSanitizeHTML(t *testing.T) {
	t.Run("strips script and event handlers", func(t *testing.T) {
		in := `<p onclick="alert(1)">Hello</p><script>alert(2)</script><img src="https://example.com/a.png" onerror="alert(3)">`
		out := SanitizeHTML(in)
		if strings.Contains(out, "<script") || strings.Contains(out, "onclick") || strings.Contains(out, "onerror") {
			t.Fatalf("unexpected dangerous HTML remained: %s", out)
		}
		if !strings.Contains(out, "<p>Hello</p>") {
			t.Fatalf("expected safe paragraph to remain, got: %s", out)
		}
	})

	t.Run("strips arbitrary iframe src but keeps youtube embed", func(t *testing.T) {
		evil := `<iframe src="https://evil.example/phish"></iframe>`
		evilOut := SanitizeHTML(evil)
		if strings.Contains(evilOut, "evil.example") {
			t.Fatalf("expected non-youtube iframe src to be stripped, got: %s", evilOut)
		}

		good := `<div data-youtube-video=""><iframe src="https://www.youtube.com/embed/dQw4w9WgXcQ" width="640" height="480" allowfullscreen></iframe></div>`
		goodOut := SanitizeHTML(good)
		if !strings.Contains(goodOut, `src="https://www.youtube.com/embed/dQw4w9WgXcQ"`) {
			t.Fatalf("expected youtube embed iframe to be preserved, got: %s", goodOut)
		}
		if !strings.Contains(goodOut, `data-youtube-video=""`) {
			t.Fatalf("expected data-youtube-video wrapper to be preserved, got: %s", goodOut)
		}
	})

	t.Run("preserves spoiler and safe inline styles", func(t *testing.T) {
		in := `<p style="margin-left: 30px; text-align: center"><span data-spoiler="">Secret</span></p>`
		out := SanitizeHTML(in)
		if !strings.Contains(out, `data-spoiler=""`) || !strings.Contains(out, "margin-left") || !strings.Contains(out, "text-align") {
			t.Fatalf("expected spoiler and alignment styles to be preserved, got: %s", out)
		}
	})

	t.Run("concurrent safety", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 0; i < 32; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				out := SanitizeHTML(`<p>test</p><iframe src="https://www.youtube-nocookie.com/embed/abc_123"></iframe><script>x()</script>`)
				if strings.Contains(out, "<script") {
					t.Errorf("script tag survived: %s", out)
				}
			}()
		}
		wg.Wait()
	})
}
