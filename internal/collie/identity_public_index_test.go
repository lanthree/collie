package collie

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lihuanyu0w0/collie/web"
)

func TestIdentityPublicIndexStaysStatic(t *testing.T) {
	h := newTestPeerHub(t, "PrivateIdentity")
	h.srv.web = web.FS
	handler := h.srv.Routes()
	get := func(path, method, etag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Accept-Encoding", "gzip")
		r.Header.Set("If-None-Match", etag)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	original := get("/", http.MethodGet, "")
	if original.Code != 200 {
		t.Fatal(original.Code)
	}
	for _, size := range []int{48 * 1024, 64 * 1024} {
		avatar := dataURL("image/png", pngBytes(size-8))
		if err := h.sup.saveKV(kvIdentityName, "PrivateNicknameNeverPublic"); err != nil {
			t.Fatal(err)
		}
		if err := h.sup.saveKV(kvIdentityAvatar, avatar); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"/", "/index.html"} {
			response := get(path, http.MethodGet, "")
			if response.Code != 200 || !bytes.Equal(response.Body.Bytes(), original.Body.Bytes()) || response.Header().Get("ETag") != original.Header().Get("ETag") {
				t.Fatal("public document or gzip changed with private identity")
			}
			if get(path, http.MethodGet, original.Header().Get("ETag")).Code != 304 {
				t.Fatal("304 regression")
			}
			head := get(path, http.MethodHead, "")
			if head.Code != 200 || head.Body.Len() != 0 || head.Header().Get("Content-Length") != original.Header().Get("Content-Length") {
				t.Fatal("HEAD regression")
			}
		}
		t.Logf("avatar %d KiB: public index gzip unchanged at %d bytes", size/1024, original.Body.Len())
	}
	if get("/api/identity", http.MethodGet, "").Code != 401 {
		t.Fatal("identity must require authentication")
	}
}
