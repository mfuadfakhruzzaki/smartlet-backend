package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"swiflet-backend/internal/config"
	"swiflet-backend/internal/services"
)

// By default, emulate a private, directory-backed bucket on loopback. CI also
// runs the same client against a separate S3Mock container with a fresh bucket.
func TestEBookRoundTrip(t *testing.T) {
	dir := t.TempDir()
	bucket := "ebook-test"
	endpoint := ""
	if os.Getenv("SMARTLET_S3MOCK") == "isolated-ci" {
		endpoint = "http://127.0.0.1:49090"
	} else {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") == "" {
				w.WriteHeader(403)
				return
			}
			if r.Method == http.MethodHead && strings.TrimSuffix(r.URL.Path, "/") == "/"+bucket {
				w.WriteHeader(200)
				return
			}
			prefix := "/" + bucket + "/ebooks/"
			name, ok := strings.CutPrefix(r.URL.Path, prefix)
			if !ok || !filepath.IsLocal(name) || filepath.Base(name) != name {
				w.WriteHeader(400)
				return
			}
			path := filepath.Join(dir, name)
			switch r.Method {
			case http.MethodPut:
				b, e := io.ReadAll(r.Body)
				if e != nil || os.WriteFile(path, b, 0600) != nil {
					w.WriteHeader(500)
					return
				}
				w.Header().Set("ETag", `"test"`)
				w.WriteHeader(200)
			case http.MethodGet:
				if _, err := os.Stat(path); os.IsNotExist(err) {
					w.WriteHeader(404)
					_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
					return
				}
				http.ServeFile(w, r, path)
			case http.MethodDelete:
				if err := os.Remove(path); err != nil {
					w.WriteHeader(500)
					return
				}
				w.WriteHeader(204)
			default:
				w.WriteHeader(405)
			}
		}))
		defer srv.Close()
		endpoint = srv.URL
	}
	cfg := &config.Config{S3: config.S3Config{Bucket: bucket, Endpoint: endpoint, AccessKey: uuid.NewString(), SecretKey: uuid.NewString()}}
	svc, err := services.NewS3Service(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CheckBucket(); err != nil {
		t.Fatal(err)
	}
	upload := NewUploadHandler(nil, svc)
	download := NewEBookHandler(nil, svc)
	content := []byte("synthetic private ebook fixture\n")
	send := func(name string) *httptest.ResponseRecorder {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, e := mw.CreateFormFile("ebook", name)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = part.Write(content); e != nil {
			t.Fatal(e)
		}
		if e = mw.Close(); e != nil {
			t.Fatal(e)
		}
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/upload/ebook", &body)
		c.Request.Header.Set("Content-Type", mw.FormDataContentType())
		upload.UploadEBookFile(c)
		return w
	}
	if w := send("not-a-book.jpg"); w.Code != 400 {
		t.Fatal(w.Code)
	}
	w := send("test.epub")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	var response struct {
		Key string `json:"key"`
	}
	if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil || !services.ValidEBookKey(response.Key) {
		t.Fatal("missing object key")
	}
	read := func(key string) *httptest.ResponseRecorder {
		out := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(out)
		c.Request = httptest.NewRequest(http.MethodGet, "/v1/ebooks/1/download", nil)
		download.serveEBook(c, key)
		return out
	}
	got := read(response.Key)
	if got.Code != 200 || !bytes.Equal(got.Body.Bytes(), content) || got.Header().Get("Content-Disposition") != "attachment" {
		t.Fatalf("download status=%d bytes=%d", got.Code, got.Body.Len())
	}
	if err = svc.DeleteFile(response.Key); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{response.Key, "/tmp/local.epub", "ebooks/../private.epub", "https://example.invalid/book.epub", "avatars/x.epub"} {
		if read(key).Code != 404 {
			t.Error("expected unavailable object")
		}
	}
	t.Logf("temporary bucket write/read/delete verified: %d bytes, missing object 404", len(content))
}

func TestStorageDisabled(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	NewUploadHandler(nil, nil).UploadEBookFile(c)
	if w.Code != 503 {
		t.Error(w.Code)
	}
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	NewEBookHandler(nil, nil).serveEBook(c, "ebooks/test.epub")
	if w.Code != 503 {
		t.Error(w.Code)
	}
	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	NewUploadHandler(nil, nil).UploadHarvestProof(c)
	if w.Code != 501 {
		t.Error(w.Code)
	}
}
