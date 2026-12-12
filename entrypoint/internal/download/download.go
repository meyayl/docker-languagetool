// Package download handles HTTPS downloads and zip extraction for ngram
// language models. The fasttext model is shipped with the image.
package download

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"

	ilog "github.com/meyayl/docker-languagetool/internal/log"
)

//go:embed downloads.yaml
var downloadsConfigData []byte

type downloadsConfig struct {
	Ngrams struct {
		Languages map[string]ngramModel `yaml:"languages"`
	} `yaml:"ngrams"`
}

// ngramModel describes one downloadable ngram archive.
type ngramModel struct {
	URL    string `yaml:"url"`
	SHA256 string `yaml:"sha256"`
}

var sha256Pattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// configPath is where an optional override of the embedded download
// configuration is read from. It is deliberately a constant: neither a command
// line argument nor an environment variable can change it.
const configPath = "/etc/languagetool/downloads.yaml"

const embeddedSource = "embedded defaults"

// stallTimeout is how long a download may receive no data at all before it is
// aborted. It limits stalls, not the total duration: a slow but steady download
// of a multi-GB archive is never cancelled. It is a variable so tests can
// shorten it.
var stallTimeout = 2 * time.Minute

// httpClient has connection and header timeouts but no overall timeout, because
// ngram archives are large and a total deadline would abort slow but healthy
// downloads. Stalls during the body transfer are caught by stallTimeout.
var httpClient = &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   30 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
	},
}

// parseConfig parses and validates a downloads configuration. Every language
// needs a URL and a lowercase hex SHA-256, so a bad edit can not silently turn
// checksum verification off.
func parseConfig(data []byte) (downloadsConfig, error) {
	var c downloadsConfig
	if err := yaml.Unmarshal(data, &c); err != nil {
		return downloadsConfig{}, fmt.Errorf("parse: %w", err)
	}
	if len(c.Ngrams.Languages) == 0 {
		return downloadsConfig{}, errors.New("no ngram languages defined")
	}
	for lang, m := range c.Ngrams.Languages {
		if m.URL == "" || !sha256Pattern.MatchString(m.SHA256) {
			return downloadsConfig{}, fmt.Errorf("ngram language %q needs a url and a lowercase hex sha256", lang)
		}
	}
	return c, nil
}

// loadConfig returns the configuration from path if that file exists, and the
// embedded configuration otherwise. A file that exists but can not be read or
// is invalid is an error; it never falls back silently, so a broken override is
// noticed. The second result names the source for logging.
func loadConfig(path string) (downloadsConfig, string, error) {
	data, source := downloadsConfigData, embeddedSource

	override, err := os.ReadFile(path) //nolint:gosec // path is the package constant, or a test file
	switch {
	case err == nil:
		data, source = override, path
	case !errors.Is(err, fs.ErrNotExist):
		return downloadsConfig{}, path, fmt.Errorf("read %s: %w", path, err)
	}

	c, err := parseConfig(data)
	if err != nil {
		return downloadsConfig{}, source, fmt.Errorf("%s: %w", source, err)
	}
	return c, source, nil
}

// DefaultConfigYAML returns the embedded default download configuration,
// preceded by a short explanatory header, as a template for a custom
// /etc/languagetool/downloads.yaml. It always returns the built-in defaults,
// even when an override file is present.
func DefaultConfigYAML() []byte {
	header := "# Ngram download configuration of the LanguageTool image.\n" +
		"# Mount a modified copy at " + configPath + " to replace the built-in list.\n" +
		"# The file replaces the built-in list completely; every language needs a url and a lowercase hex sha256.\n"
	return append([]byte(header), downloadsConfigData...)
}

// HandleNgramLanguageModels handles downloading and extracting ngram models.
// It should be called with the process running as the intended owner of
// languageModelDir (via SysProcAttr.Credential when root).
func HandleNgramLanguageModels(languageModelDir, downloadLangs string) error {
	return handleNgramLanguageModels(configPath, languageModelDir, downloadLangs)
}

func handleNgramLanguageModels(configFile, languageModelDir, downloadLangs string) error {
	if downloadLangs == "" || downloadLangs == "none" {
		ilog.Warn("\"download_ngrams_for_langs\" not provided, no ngrams will be downloaded.")
		return nil
	}
	if languageModelDir == "" {
		ilog.Error("No base path for ngram language models provided. Language Tool will not download ngram models. It will only use existing ngram models.")
		return nil
	}

	if err := validateDir(languageModelDir); err != nil {
		ilog.Error("%v", err)
		return err
	}

	if st, err := os.Stat(languageModelDir); err == nil {
		if stat, ok := st.Sys().(*syscall.Stat_t); ok {
			ilog.Info("Directory %s is owned by %d:%d", languageModelDir, stat.Uid, stat.Gid)
		}
	}

	cfg, source, err := loadConfig(configFile)
	if err != nil {
		ilog.Error("Download configuration: %v", err)
		return err
	}
	ilog.Info("Using download configuration from %s.", source)

	for _, lang := range strings.Split(downloadLangs, ",") {
		lang = strings.TrimSpace(lang)
		if lang == "none" {
			continue
		}
		model, ok := cfg.Ngrams.Languages[lang]
		if !ok {
			ilog.Error("Unknown ngrams language. Supported languages are %s.", strings.Join(sortedKeys(cfg.Ngrams.Languages), ", "))
			return fmt.Errorf("unknown ngrams language: %q", lang)
		}
		if err := downloadAndExtractNgramModel(languageModelDir, lang, model); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys(m map[string]ngramModel) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func downloadAndExtractNgramModel(modelDir, lang string, model ngramModel) error {
	langDir := filepath.Join(modelDir, lang)
	if _, err := os.Stat(langDir); err == nil {
		ilog.Info("Skipping download of ngram model for language %s: already exists.", lang)
		return nil
	}

	zipPath := filepath.Join(modelDir, "ngrams-"+lang+".zip")
	if _, err := os.Stat(zipPath); err != nil || !isValidZip(zipPath) || !fileHasSHA256(zipPath, model.SHA256) {
		ilog.Info("Downloading %q ngrams.", lang)
		if err := downloadFile(model.URL, zipPath, model.SHA256); err != nil {
			return fmt.Errorf("download ngrams %s: %w", lang, err)
		}
	}

	ilog.Info("Extracting %q ngram language model.", lang)
	if err := extractZip(zipPath, modelDir); err != nil {
		_ = os.Remove(zipPath) // best-effort cleanup of a bad archive
		return fmt.Errorf("extract ngrams %s: %w", lang, err)
	}
	_ = os.Remove(zipPath) // best-effort cleanup of the extracted archive
	return nil
}

func validateDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("directory %q not accessible: %w", dir, err)
	}

	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("unexpected stat type for %q", dir)
	}

	uid := uint32(os.Getuid()) //nolint:gosec
	gid := uint32(os.Getgid()) //nolint:gosec

	mode := uint32(info.Mode())
	var perm uint32
	switch {
	case uid == 0:
		perm = 7
	case stat.Uid == uid:
		perm = (mode >> 6) & 7
	case stat.Gid == gid:
		perm = (mode >> 3) & 7
	default:
		perm = mode & 7
	}

	canExec := perm&1 != 0
	canWrite := perm&2 != 0

	var errs []error
	if !canExec && !canWrite {
		errs = append(errs, fmt.Errorf("directory %q does not allow the user or group to enter it or write into it", dir))
	}
	if stat.Uid != uid && stat.Gid != gid {
		errs = append(errs, fmt.Errorf("directory %q is owned by %d:%d, but should be owned by uid %d and/or gid %d",
			dir, stat.Uid, stat.Gid, uid, gid))
	}

	return errors.Join(errs...)
}

// fileHasSHA256 reports whether the file at path has the given SHA-256.
func fileHasSHA256(path, want string) bool {
	f, err := os.Open(path) //nolint:gosec // path is built from the configured model directory
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }() // read-only file: a close error is irrelevant

	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return false
	}
	return hex.EncodeToString(hash.Sum(nil)) == want
}

func isValidZip(path string) bool {
	r, err := zip.OpenReader(path)
	if err != nil {
		return false
	}
	_ = r.Close() // read-only archive: a close error is irrelevant
	return true
}

// maxDownloadAttempts is the number of times a download is tried before giving
// up. A failed attempt starts over from the beginning; downloads are not resumed.
const maxDownloadAttempts = 5

// retryBaseDelay is the wait after the first failed attempt; it triples with
// every further attempt (5s, 15s, 45s, 135s). It is a variable so tests can
// shorten it.
var retryBaseDelay = 5 * time.Second

// retryableError marks failures that are worth another attempt: network
// errors, stalls, and server-side (5xx, 408, 429) responses. Everything else,
// such as a 404, a checksum mismatch or a local disk error, fails immediately.
type retryableError struct{ err error }

func (e *retryableError) Error() string { return e.err.Error() }
func (e *retryableError) Unwrap() error { return e.err }

// trackingWriter remembers the first error of the wrapped writer, so a local
// write failure (for example a full disk) can be told apart from a network
// read failure.
type trackingWriter struct {
	w   io.Writer
	err error
}

func (t *trackingWriter) Write(p []byte) (int, error) {
	n, err := t.w.Write(p)
	if err != nil && t.err == nil {
		t.err = err
	}
	return n, err
}

// downloadFile downloads url to destPath, trying up to maxDownloadAttempts
// times with a growing wait in between when the failure is retryable. If
// wantSHA256 is not empty, an attempt fails and the file is removed unless its
// SHA-256 matches. Every attempt starts from scratch.
func downloadFile(url, destPath, wantSHA256 string) error {
	delay := retryBaseDelay
	for attempt := 1; ; attempt++ {
		err := downloadOnce(url, destPath, wantSHA256)
		var retryable *retryableError
		if err == nil || !errors.As(err, &retryable) {
			return err
		}
		if attempt == maxDownloadAttempts {
			return fmt.Errorf("giving up after %d attempts: %w", attempt, err)
		}
		ilog.Warn("Download attempt %d/%d failed: %v. Retrying in %s.", attempt, maxDownloadAttempts, err, delay)
		time.Sleep(delay)
		delay *= 3
	}
}

// downloadOnce performs a single download attempt.
func downloadOnce(url, destPath, wantSHA256 string) (err error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build request for %s: %w", url, err)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		_ = os.Remove(destPath) // best-effort cleanup of a partial file
		return &retryableError{fmt.Errorf("GET %s: %w", url, err)}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_ = os.Remove(destPath) // best-effort cleanup of a partial file
		statusErr := fmt.Errorf("GET %s: status %s", url, resp.Status)
		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusRequestTimeout {
			return &retryableError{statusErr}
		}
		return statusErr
	}

	f, err := os.Create(destPath) //nolint:gosec // destination is built from fixed names inside the configured directory
	if err != nil {
		return fmt.Errorf("create %s: %w", destPath, err)
	}
	defer func() {
		// A failed close of a written file can mean lost data, so report it
		// and do not leave a possibly truncated file behind.
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", destPath, cerr)
		}
		if err != nil {
			_ = os.Remove(destPath) // best-effort cleanup of a partial file
		}
	}()

	// Cancel the request if no data arrives for stallTimeout; every received
	// chunk restarts the timer.
	var stalled atomic.Bool
	timer := time.AfterFunc(stallTimeout, func() {
		stalled.Store(true)
		cancel()
	})
	defer timer.Stop()
	body := &stallReader{r: resp.Body, timer: timer, timeout: stallTimeout}

	pw := &progressWriter{total: resp.ContentLength}
	hash := sha256.New()
	file := &trackingWriter{w: f}
	w := io.MultiWriter(file, pw, hash)
	if _, err := io.Copy(w, body); err != nil {
		switch {
		case file.err != nil:
			return fmt.Errorf("write %s: %w", destPath, file.err) // local problem, retrying will not help
		case stalled.Load():
			return &retryableError{fmt.Errorf("download %s: stalled, no data received for %s", url, stallTimeout)}
		default:
			return &retryableError{fmt.Errorf("download %s: %w", url, err)}
		}
	}
	if got := hex.EncodeToString(hash.Sum(nil)); wantSHA256 != "" && got != wantSHA256 {
		return fmt.Errorf("checksum mismatch for %s: got sha256 %s, want %s", url, got, wantSHA256)
	}
	return nil
}

// stallReader restarts timer whenever data is read, so the timer only fires
// when the source stops delivering.
type stallReader struct {
	r       io.Reader
	timer   *time.Timer
	timeout time.Duration
}

func (s *stallReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if n > 0 {
		s.timer.Reset(s.timeout)
	}
	return n, err
}

type progressWriter struct {
	total     int64
	written   int64
	lastPrint int64
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	n := len(p)
	pw.written += int64(n)
	const printEvery = 10 * 1024 * 1024 // 10 MB
	if pw.written-pw.lastPrint >= printEvery {
		if pw.total > 0 {
			pct := pw.written * 100 / pw.total
			ilog.Line("  Downloaded %d MB (%d%%)", pw.written/(1024*1024), pct)
		} else {
			ilog.Line("  Downloaded %d MB", pw.written/(1024*1024))
		}
		pw.lastPrint = pw.written
	}
	return n, nil
}

func extractZip(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open zip %s: %w", zipPath, err)
	}
	defer func() { _ = r.Close() }() // read-only archive: a close error is irrelevant

	destDir = filepath.Clean(destDir)

	for _, f := range r.File {
		target := filepath.Join(destDir, filepath.FromSlash(f.Name))

		// guard against zip-slip path traversal
		if !strings.HasPrefix(filepath.Clean(target)+string(os.PathSeparator),
			destDir+string(os.PathSeparator)) {
			return fmt.Errorf("illegal path in zip: %q", f.Name)
		}

		ilog.Line("  Extracting: %s", f.Name)

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, f.Mode()); err != nil {
				return err
			}
			continue
		}

		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil { //nolint:gosec // extracted model directories must be traversable; the zip-slip check above guards the path
			return err
		}

		if err := extractZipFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func extractZipFile(f *zip.File, target string) (err error) {
	rc, err := f.Open()
	if err != nil {
		return fmt.Errorf("open zip entry %s: %w", f.Name, err)
	}
	defer rc.Close()

	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode()) //nolint:gosec // target was validated against zip-slip by the caller
	if err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}
	defer func() {
		// A failed close of a written file can mean lost data, so report it.
		if cerr := out.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("close %s: %w", target, cerr)
		}
	}()

	_, err = io.Copy(out, rc) //nolint:gosec // ngram zip files are from trusted URLs embedded in downloads.yaml
	return err
}
