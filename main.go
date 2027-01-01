package main

import (
	"compress/gzip"
	"embed"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
)

//go:embed all:assets all:content/haoel all:content/articles all:content/list all:uploads
var site embed.FS

type archiveFS struct{ fs.FS }

func (f archiveFS) Open(name string) (fs.File, error) {
	// Article 5075 uses an en dash in an image URL, which go:embed rejects in file names.
	return f.FS.Open(strings.ReplaceAll(name, "-–-", "-"))
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	for prefix, dir := range map[string]string{
		"/assets":   "assets",
		"/haoel":    "content/haoel",
		"/articles": "content/articles",
		"/page":     "content/list",
		"/uploads":  "uploads",
	} {
		files, err := fs.Sub(site, dir)
		if err != nil {
			panic(err)
		}
		mux.Handle(prefix+"/", http.StripPrefix(prefix, http.FileServer(http.FS(archiveFS{files}))))
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := &response{ResponseWriter: w, req: r}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/":
			http.Redirect(res, r, "/page/1.html", http.StatusFound)
		case r.Method == http.MethodGet || r.Method == http.MethodHead:
			mux.ServeHTTP(res, r)
		default:
			http.NotFound(res, r)
		}
		if res.gz != nil {
			res.gz.Close()
			res.gz.Reset(io.Discard)
			gzipWriters.Put(res.gz)
		}
		log.Printf("%s %s %q %d", r.RemoteAddr, r.Method, r.URL.Path, res.status)
	})
}

var gzipWriters = sync.Pool{New: func() any { return gzip.NewWriter(io.Discard) }}

type response struct {
	http.ResponseWriter
	req    *http.Request
	status int
	gz     *gzip.Writer
}

func (w *response) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	h := w.Header()
	if status == http.StatusOK && strings.HasPrefix(h.Get("Content-Type"), "text/") {
		h.Add("Vary", "Accept-Encoding")
		// Range offsets and the original Content-Length refer to uncompressed bytes.
		if w.req.Method == http.MethodGet && w.req.Header.Get("Range") == "" && acceptsGzip(w.req.Header) {
			h.Del("Content-Length")
			h.Set("Content-Encoding", "gzip")
			w.gz = gzipWriters.Get().(*gzip.Writer)
			w.gz.Reset(w.ResponseWriter)
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *response) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	if w.gz != nil {
		return w.gz.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

func acceptsGzip(h http.Header) bool {
	for _, item := range strings.Split(strings.Join(h.Values("Accept-Encoding"), ","), ",") {
		encoding, params, err := mime.ParseMediaType(item)
		if err != nil || encoding != "gzip" {
			continue
		}
		q, ok := params["q"]
		if !ok {
			return true
		}
		weight, err := strconv.ParseFloat(q, 64)
		return err == nil && weight > 0 && weight <= 1
	}
	return false
}

func main() {
	log.Println("[酷壳 Cool Shell Forever 电子存档]")
	log.Println()
	log.Println("芝兰生于深谷，不以无人而不芳")
	log.Println("君子修身养德，不以穷困而改志")
	log.Println()
	log.Println("感恩皓叔的无私分享，以及总在最需要的时刻愿意花时间给予指导和帮助。")
	log.Println()
	log.Println("工具使用：")
	log.Println("    如果你需要改变端口，可以使用环境变量 PORT 来指定端口，例如：")
	log.Println("    PORT=8080 ./forever-coolshell ")

	port := "8080"
	portEnv := os.Getenv("PORT")
	p, err := strconv.ParseInt(portEnv, 10, 64)
	if err != nil {
		log.Println("使用默认端口", port)
	} else {
		port = strconv.FormatInt(p, 10)
		log.Println("使用指定端口", port)
	}

	if err := http.ListenAndServe(":"+port, newHandler()); err != nil {
		log.Fatal(err)
	}
}
