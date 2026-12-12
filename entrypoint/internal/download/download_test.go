package download

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsValidZip(t *testing.T) {
	dir := t.TempDir()

	// Create a valid zip
	validPath := filepath.Join(dir, "valid.zip")
	w, err := os.Create(validPath)
	if err != nil {
		t.Fatalf("create valid zip: %v", err)
	}
	zw := zip.NewWriter(w)
	f, err := zw.Create("test.txt")
	if err != nil {
		t.Fatalf("zip create entry: %v", err)
	}
	if _, err := f.Write([]byte("hello")); err != nil {
		t.Fatalf("zip write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("file close: %v", err)
	}

	if !isValidZip(validPath) {
		t.Error("expected valid zip to return true")
	}

	// Truncated / corrupt zip
	invalidPath := filepath.Join(dir, "invalid.zip")
	if err := os.WriteFile(invalidPath, []byte("not a zip"), 0644); err != nil {
		t.Fatal(err)
	}
	if isValidZip(invalidPath) {
		t.Error("expected corrupt zip to return false")
	}

	// Non-existent
	if isValidZip(filepath.Join(dir, "nosuchfile.zip")) {
		t.Error("expected missing file to return false")
	}
}

func TestExtractZip(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "test.zip")
	destDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Build a zip with a file and a directory entry
	w, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(w)
	dh := &zip.FileHeader{Name: "subdir/"}
	dh.SetMode(0755 | os.ModeDir)
	var headerErr error
	if _, headerErr = zw.CreateHeader(dh); headerErr != nil {
		t.Fatalf("zip create dir header: %v", headerErr)
	}
	f, err := zw.Create("subdir/hello.txt")
	if err != nil {
		t.Fatalf("zip create entry: %v", err)
	}
	var writeErr error
	if _, writeErr = f.Write([]byte("hello world")); writeErr != nil {
		t.Fatalf("zip write: %v", writeErr)
	}
	if closeErr := zw.Close(); closeErr != nil {
		t.Fatalf("zip close: %v", closeErr)
	}
	if closeErr := w.Close(); closeErr != nil {
		t.Fatalf("file close: %v", closeErr)
	}

	if extractErr := extractZip(zipPath, destDir); extractErr != nil {
		t.Fatalf("extractZip: %v", extractErr)
	}

	content, err := os.ReadFile(filepath.Join(destDir, "subdir", "hello.txt"))
	if err != nil {
		t.Fatalf("read extracted file: %v", err)
	}
	if string(content) != "hello world" {
		t.Errorf("got %q, want %q", string(content), "hello world")
	}
}

func TestExtractZipPathTraversal(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "evil.zip")
	destDir := filepath.Join(dir, "out")
	if err := os.MkdirAll(destDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Build a zip with a path-traversal entry
	w, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(w)
	f, err := zw.Create("../evil.txt")
	if err != nil {
		t.Fatalf("zip create entry: %v", err)
	}
	var writeErr error
	if _, writeErr = f.Write([]byte("pwned")); writeErr != nil {
		t.Fatalf("zip write: %v", writeErr)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("file close: %v", err)
	}

	if err := extractZip(zipPath, destDir); err == nil {
		t.Fatal("expected error for path traversal")
	}
}

func TestDownloadFile(t *testing.T) {
	body := []byte("test content")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write(body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "downloaded.bin")

	if err := downloadFile(srv.URL+"/test", dest, sumHex(body)); err != nil {
		t.Fatalf("downloadFile: %v", err)
	}

	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if string(got) != string(body) {
		t.Errorf("got %q, want %q", got, body)
	}
}

func TestDownloadFileHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer srv.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "fail.bin")

	err := downloadFile(srv.URL+"/missing", dest, "")
	if err == nil {
		t.Fatal("expected error for 404")
	}
}

func sumHex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestDownloadFileChecksumMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write([]byte("tampered content")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "bad.bin")

	err := downloadFile(srv.URL+"/test", dest, sumHex([]byte("test content")))
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Errorf("file with wrong checksum must be removed, stat error: %v", statErr)
	}
}

func TestFileHasSHA256(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.bin")
	if err := os.WriteFile(path, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !fileHasSHA256(path, sumHex([]byte("abc"))) {
		t.Error("matching checksum not recognised")
	}
	if fileHasSHA256(path, sumHex([]byte("other"))) {
		t.Error("non-matching checksum accepted")
	}
	if fileHasSHA256(path+".missing", sumHex([]byte("abc"))) {
		t.Error("missing file must not match")
	}
}

func TestEmbeddedChecksums(t *testing.T) {
	cfg, err := parseConfig(downloadsConfigData)
	if err != nil {
		t.Fatalf("embedded downloads.yaml: %v", err)
	}
	for _, lang := range []string{"en", "de", "es", "fr", "nl"} {
		if _, ok := cfg.Ngrams.Languages[lang]; !ok {
			t.Errorf("language %q missing in downloads.yaml", lang)
		}
	}
}

const validOverride = `ngrams:
  languages:
    xx:
      url: "https://example.invalid/ngrams-xx.zip"
      sha256: "` + "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" + `"
`

func TestLoadConfigFallsBackToEmbedded(t *testing.T) {
	cfg, source, err := loadConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("missing override must fall back to embedded config: %v", err)
	}
	if source != embeddedSource {
		t.Errorf("source = %q, want %q", source, embeddedSource)
	}
	if _, ok := cfg.Ngrams.Languages["en"]; !ok {
		t.Error("embedded config should contain \"en\"")
	}
}

func TestLoadConfigUsesOverride(t *testing.T) {
	path := filepath.Join(t.TempDir(), "downloads.yaml")
	if err := os.WriteFile(path, []byte(validOverride), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, source, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig: %v", err)
	}
	if source != path {
		t.Errorf("source = %q, want %q", source, path)
	}
	if _, ok := cfg.Ngrams.Languages["xx"]; !ok || len(cfg.Ngrams.Languages) != 1 {
		t.Errorf("override must replace the embedded config, got %v", cfg.Ngrams.Languages)
	}
}

func TestLoadConfigRejectsBrokenOverride(t *testing.T) {
	cases := map[string]string{
		"invalid yaml":    "ngrams: [",
		"no languages":    "ngrams:\n  languages: {}\n",
		"missing sha256":  "ngrams:\n  languages:\n    xx:\n      url: \"https://example.invalid/x.zip\"\n",
		"uppercase sha":   "ngrams:\n  languages:\n    xx:\n      url: \"https://example.invalid/x.zip\"\n      sha256: \"" + strings.Repeat("A", 64) + "\"\n",
		"missing the url": "ngrams:\n  languages:\n    xx:\n      sha256: \"" + strings.Repeat("a", 64) + "\"\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "downloads.yaml")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := loadConfig(path); err == nil {
				t.Error("expected an error; a broken override must not fall back silently")
			}
		})
	}
}

func TestLoadConfigUnreadableOverrideIsError(t *testing.T) {
	// A directory at the config path exists but can not be read as a file.
	if _, _, err := loadConfig(t.TempDir()); err == nil {
		t.Error("expected an error when the override path is not a readable file")
	}
}

func TestHandleNgramLanguageModelsRejectsUnknownLanguage(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "downloads.yaml")
	if err := os.WriteFile(cfgPath, []byte(validOverride), 0o600); err != nil {
		t.Fatal(err)
	}
	// "en" exists in the embedded config but not in the override that replaces it.
	err := handleNgramLanguageModels(cfgPath, t.TempDir(), "en")
	if err == nil || !strings.Contains(err.Error(), "unknown ngrams language") {
		t.Errorf("expected unknown language error, got %v", err)
	}
}

func TestDefaultConfigYAMLIsValidTemplate(t *testing.T) {
	out := DefaultConfigYAML()
	got, err := parseConfig(out)
	if err != nil {
		t.Fatalf("generated template must be a valid config: %v", err)
	}
	want, err := parseConfig(downloadsConfigData)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Ngrams.Languages) != len(want.Ngrams.Languages) {
		t.Errorf("template has %d languages, want %d", len(got.Ngrams.Languages), len(want.Ngrams.Languages))
	}
	for lang, m := range want.Ngrams.Languages {
		if got.Ngrams.Languages[lang] != m {
			t.Errorf("language %q differs: got %+v, want %+v", lang, got.Ngrams.Languages[lang], m)
		}
	}
	if !strings.Contains(string(out), configPath) {
		t.Errorf("header should mention %s", configPath)
	}
}
