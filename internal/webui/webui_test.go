package webui

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, handler http.Handler, target string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, target, nil)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func hashedAssetPath(t *testing.T) string {
	t.Helper()
	for name := range loadAssets() {
		if strings.HasPrefix(name, "assets/") && strings.HasSuffix(name, ".js") {
			return "/" + name
		}
	}
	t.Fatal("no hashed JS asset in embedded dist")
	return ""
}

func TestIndexNoCacheAndSPAFallback(t *testing.T) {
	handler := Handler()
	for _, target := range []string{"/", "/index.html", "/instances/abc"} {
		rec := get(t, handler, target, nil)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", target, rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
			t.Errorf("GET %s Cache-Control = %q, want no-cache", target, got)
		}
		if rec.Header().Get("ETag") == "" {
			t.Errorf("GET %s missing ETag", target)
		}
	}
}

func TestHashedAssetImmutableAndGzip(t *testing.T) {
	handler := Handler()
	target := hashedAssetPath(t)

	plain := get(t, handler, target, nil)
	if plain.Code != http.StatusOK {
		t.Fatalf("GET %s = %d", target, plain.Code)
	}
	if got := plain.Header().Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q, want immutable year-long cache", got)
	}
	if plain.Header().Get("Content-Encoding") != "" {
		t.Errorf("plain request got Content-Encoding %q", plain.Header().Get("Content-Encoding"))
	}

	zipped := get(t, handler, target, map[string]string{"Accept-Encoding": "gzip"})
	if zipped.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("gzip request Content-Encoding = %q", zipped.Header().Get("Content-Encoding"))
	}
	if zipped.Body.Len() >= plain.Body.Len() {
		t.Errorf("gzipped body %d bytes not smaller than plain %d", zipped.Body.Len(), plain.Body.Len())
	}
	reader, err := gzip.NewReader(zipped.Body)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != plain.Body.String() {
		t.Error("gzipped body does not decode to the plain body")
	}

	// q=0 must be honoured.
	refused := get(t, handler, target, map[string]string{"Accept-Encoding": "gzip;q=0"})
	if refused.Header().Get("Content-Encoding") != "" {
		t.Error("gzip;q=0 request still received gzip")
	}
}

func TestETagRevalidationAndMissingAsset(t *testing.T) {
	handler := Handler()
	first := get(t, handler, "/", nil)
	etag := first.Header().Get("ETag")
	second := get(t, handler, "/", map[string]string{"If-None-Match": etag})
	if second.Code != http.StatusNotModified {
		t.Errorf("If-None-Match revalidation = %d, want 304", second.Code)
	}
	if rec := get(t, handler, "/assets/index-deadbeef.js", nil); rec.Code != http.StatusNotFound {
		t.Errorf("missing hashed asset = %d, want 404 (not SPA HTML)", rec.Code)
	}
}

func TestCacheControlClassification(t *testing.T) {
	cases := map[string]string{
		"index.html":               "no-cache",
		"assets/index-AbC12345.js": "public, max-age=31536000, immutable",
		"assets/plain.js":          "public, max-age=3600",
		"favicon.ico":              "public, max-age=3600",
	}
	for name, want := range cases {
		if got := cacheControl(name); got != want {
			t.Errorf("cacheControl(%q) = %q, want %q", name, got, want)
		}
	}
}
