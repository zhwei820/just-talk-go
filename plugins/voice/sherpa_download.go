package voice

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var errSherpaDownloading = errors.New("本地模型下载中，完成后再录音")

// model.int8.onnx comes first: sherpaModelPresent requires tokens.txt, so a
// directory is never treated as complete while the model is still downloading.
var sherpaModelFiles = []string{"model.int8.onnx", "tokens.txt"}

// Tried in order; hf-mirror.com serves the same files where huggingface.co is unreachable.
var sherpaModelBaseURLs = []string{
	"https://huggingface.co/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main/",
	"https://hf-mirror.com/csukuangfj/sherpa-onnx-sense-voice-zh-en-ja-ko-yue-2024-07-17/resolve/main/",
}

var sherpaHTTPClient = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	TLSHandshakeTimeout:   15 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
}}

var sherpaDownload struct {
	sync.Mutex
	running bool
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func sherpaModelPresent(dir string) bool {
	hasModel := fileExists(filepath.Join(dir, "model.int8.onnx")) || fileExists(filepath.Join(dir, "model.onnx"))
	return hasModel && fileExists(filepath.Join(dir, "tokens.txt"))
}

// downloadSherpaModel fetches the missing model files into dir. Only one
// download runs at a time; concurrent callers get errSherpaDownloading.
func downloadSherpaModel(ctx context.Context, dir string, logger *slog.Logger) error {
	sherpaDownload.Lock()
	if sherpaDownload.running {
		sherpaDownload.Unlock()
		return errSherpaDownloading
	}
	sherpaDownload.running = true
	sherpaDownload.Unlock()
	defer func() {
		sherpaDownload.Lock()
		sherpaDownload.running = false
		sherpaDownload.Unlock()
	}()

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建模型目录失败: %w", err)
	}
	for _, name := range sherpaModelFiles {
		dst := filepath.Join(dir, name)
		if fileExists(dst) || (name == "model.int8.onnx" && fileExists(filepath.Join(dir, "model.onnx"))) {
			continue
		}
		var err error
		for _, base := range sherpaModelBaseURLs {
			if err = downloadFile(ctx, base+name, dst, logger); err == nil {
				break
			}
			logger.Warn("sherpa model download failed", "url", base+name, "error", err)
		}
		if err != nil {
			return fmt.Errorf("下载本地模型失败（可按 README 手动下载到 %s）: %w", dir, err)
		}
	}
	return nil
}

// downloadFile writes to dst+".part" and renames on success, so an interrupted
// download never leaves a truncated file under the final name.
func downloadFile(ctx context.Context, url, dst string, logger *slog.Logger) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := sherpaHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}

	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	logger.Info("sherpa model downloading", "file", filepath.Base(dst), "url", url, "size_mb", resp.ContentLength>>20)
	start := time.Now()
	_, err = io.Copy(f, &progressReader{r: resp.Body, total: resp.ContentLength, name: filepath.Base(dst), logger: logger})
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && resp.ContentLength > 0 {
		if st, serr := os.Stat(tmp); serr == nil && st.Size() != resp.ContentLength {
			err = fmt.Errorf("下载不完整: %d/%d 字节", st.Size(), resp.ContentLength)
		}
	}
	if err == nil {
		err = os.Rename(tmp, dst)
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	logger.Info("sherpa model downloaded", "file", filepath.Base(dst), "elapsed", time.Since(start).Round(time.Second))
	return nil
}

type progressReader struct {
	r      io.Reader
	total  int64
	read   int64
	logged int64
	name   string
	logger *slog.Logger
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.read += int64(n)
	if p.total > 0 {
		if pct := p.read * 100 / p.total; pct/10 > p.logged/10 && pct < 100 {
			p.logged = pct
			p.logger.Info("sherpa model downloading", "file", p.name, "progress", fmt.Sprintf("%d%%", pct))
		}
	}
	return n, err
}
