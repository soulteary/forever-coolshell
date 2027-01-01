package main

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
)

func TestRoutes(t *testing.T) {
	h := newHandler()
	get := func(path string, status int) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != status {
			t.Errorf("GET %s = %d, want %d", path, w.Code, status)
		}
		return w
	}
	if loc := get("/", http.StatusFound).Header().Get("Location"); loc != "/page/1.html" {
		t.Errorf("unexpected redirect to %q", loc)
	}
	get("/unknown", http.StatusNotFound)
	get("/articles/missing.html", http.StatusNotFound)
	get("/haoel", http.StatusMovedPermanently)
	get("/haoel/index.html", http.StatusMovedPermanently)

	for path, file := range map[string]string{
		"/page/1.html":            "content/list/1.html",
		"/articles/1007.html":     "content/articles/1007.html",
		"/haoel/":                 "content/haoel/index.html",
		"/assets/all.min.css":     "assets/all.min.css",
		"/uploads/2009/03/01.gif": "uploads/2009/03/01.gif",
		"/uploads/2011/07/Time-changes-in-year-1927-for-China-–-ShanghaiS.png": "uploads/2011/07/Time-changes-in-year-1927-for-China-ShanghaiS.png",
		"/uploads/2012/05/overview2.png?w=594&h=699":                           "uploads/2012/05/overview2.png",
	} {
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(get(path, http.StatusOK).Body.Bytes(), want) {
			t.Errorf("GET %s differs from %s", path, file)
		}
	}
}

func TestPageResponses(t *testing.T) {
	h := newHandler()
	page, err := os.ReadFile("content/list/1.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, method, accept, byteRange string
		status                          int
		encoding                        string
		want                            []byte
	}{
		{"head", "HEAD", "gzip", "", http.StatusOK, "", nil},
		{"gzip", "GET", "br, gzip", "", http.StatusOK, "gzip", page},
		{"weighted", "GET", "GZip; q=0.5", "", http.StatusOK, "gzip", page},
		{"identity", "GET", "gzip;q=0", "", http.StatusOK, "", page},
		{"other", "GET", "br", "", http.StatusOK, "", page},
		{"range", "GET", "gzip", "bytes=0-15", http.StatusPartialContent, "", page[:16]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/page/1.html", nil)
			if tc.accept != "" {
				req.Header.Set("Accept-Encoding", tc.accept)
			}
			if tc.byteRange != "" {
				req.Header.Set("Range", tc.byteRange)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("status = %d, want %d", w.Code, tc.status)
			}
			header := w.Result().Header
			if got := header.Get("Content-Encoding"); got != tc.encoding {
				t.Fatalf("Content-Encoding = %q, want %q", got, tc.encoding)
			}
			if tc.status == http.StatusOK && header.Get("Vary") != "Accept-Encoding" {
				t.Error("missing Vary: Accept-Encoding")
			}
			if tc.method == "HEAD" && header.Get("Content-Length") != strconv.Itoa(len(page)) {
				t.Error("unexpected HEAD content length")
			}
			got := w.Body.Bytes()
			if tc.encoding == "gzip" {
				if header.Get("Content-Length") != "" {
					t.Error("unexpected Content-Length for streaming gzip")
				}
				z, err := gzip.NewReader(w.Body)
				if err != nil {
					t.Fatal(err)
				}
				defer z.Close()
				got, err = io.ReadAll(z)
				if err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(got, tc.want) {
				t.Error("unexpected response body")
			}
		})
	}
}
