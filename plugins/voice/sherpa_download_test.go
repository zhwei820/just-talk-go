package voice

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadSherpaModelFallsBackToMirror(t *testing.T) {
	primary := httptest.NewServer(http.NotFoundHandler())
	defer primary.Close()
	mirror := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "content of "+filepath.Base(r.URL.Path))
	}))
	defer mirror.Close()

	old := sherpaModelBaseURLs
	sherpaModelBaseURLs = []string{primary.URL + "/", mirror.URL + "/"}
	defer func() { sherpaModelBaseURLs = old }()

	dir := filepath.Join(t.TempDir(), "sense-voice")
	if sherpaModelPresent(dir) {
		t.Fatal("empty dir reported as present")
	}
	if err := downloadSherpaModel(context.Background(), dir, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
		t.Fatalf("download: %v", err)
	}
	for _, name := range sherpaModelFiles {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != "content of "+name {
			t.Fatalf("%s = %q, %v", name, got, err)
		}
		if fileExists(filepath.Join(dir, name+".part")) {
			t.Fatalf("%s.part left behind", name)
		}
	}
	if !sherpaModelPresent(dir) {
		t.Fatal("model not present after download")
	}
}

func TestDownloadSherpaModelFailureLeavesNoFiles(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	old := sherpaModelBaseURLs
	sherpaModelBaseURLs = []string{srv.URL + "/"}
	defer func() { sherpaModelBaseURLs = old }()

	dir := t.TempDir()
	if err := downloadSherpaModel(context.Background(), dir, slog.New(slog.NewTextHandler(io.Discard, nil))); err == nil {
		t.Fatal("expected error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("dir not empty: %v", entries)
	}
	if sherpaDownload.running {
		t.Fatal("running flag not reset")
	}
}
