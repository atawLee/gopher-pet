package llm

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopher-pet/internal/atomicfile"
)

const modelName = "qwen2.5-coder-1.5b-instruct-q4_k_m.gguf"
const modelURL = "https://huggingface.co/Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF/resolve/f86cb2c1fa58255f8052cc32aeede1b7482d4361/" + modelName
const digest = "cc324af070c2ecbfd324a30884d2f951a7ff756aba85cb811a6ec436933bb046"
const size = 1117320768

func modelPath(dir string) string { return filepath.Join(dir, "models", modelName) }
func marker(dir string) string    { return filepath.Join(dir, "llama-cli.path") }
func Disable(dir string) error {
	if err := os.Remove(marker(dir)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func Setup(dir string) error {
	bin, err := exec.LookPath("llama-cli")
	if err != nil {
		brew, err := exec.LookPath("brew")
		if err != nil {
			return fmt.Errorf("llama.cpp의 llama-cli를 먼저 설치하세요")
		}
		cmd := exec.Command(brew, "install", "llama.cpp")
		cmd.Env = append(os.Environ(), "HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_INSTALL_CLEANUP=1")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err = cmd.Run(); err != nil {
			return err
		}
		bin, err = exec.LookPath("llama-cli")
		if err != nil {
			return err
		}
	}
	path := modelPath(dir)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if f, err := os.Open(path); err == nil {
		defer f.Close()
		if err = verify(f, io.Discard); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	} else if os.IsNotExist(err) {
		fmt.Println("Qwen2.5-Coder 1.5B Instruct Q4_K_M 다운로드 (1.12 GB)")
		if err = download(path); err != nil {
			return err
		}
	} else {
		return err
	}
	fmt.Println("모델 검증 완료", path)
	return atomicfile.Write(marker(dir), []byte(bin), 0600)
}

func verify(src io.Reader, dst io.Writer) error {
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(src, size+1))
	if err != nil {
		return err
	}
	if n != size || fmt.Sprintf("%x", h.Sum(nil)) != digest {
		return fmt.Errorf("모델 크기 또는 SHA-256 불일치 (%d bytes)", n)
	}
	return nil
}

func download(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	f, err := os.CreateTemp(filepath.Dir(path), ".gguf-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	const chunk int64 = 16 << 20
	var wg sync.WaitGroup
	var failures [4]error
	for i := range failures {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for start := int64(worker) * chunk; start < size; start += int64(len(failures)) * chunk {
				end := min(start+chunk, size) - 1
				var last error
				for attempt := 0; attempt < 5; attempt++ {
					last = fetch(ctx, f, start, end)
					if last == nil {
						break
					}
					if ctx.Err() != nil {
						break
					}
					time.Sleep(time.Duration(attempt+1) * time.Second)
				}
				if last != nil {
					failures[worker] = last
					cancel()
					return
				}
			}
		}(i)
	}
	wg.Wait()
	err = errors.Join(failures[:]...)
	if err == nil {
		err = verify(io.NewSectionReader(f, 0, size), io.Discard)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func Enabled(dir string) bool {
	data, err := os.ReadFile(marker(dir))
	if err != nil {
		return false
	}
	bin := strings.TrimSpace(string(data))
	st, err := os.Stat(bin)
	if !filepath.IsAbs(bin) || err != nil || !st.Mode().IsRegular() || st.Mode()&0111 == 0 {
		return false
	}
	st, err = os.Stat(modelPath(dir))
	return err == nil && st.Mode().IsRegular() && st.Size() == size
}

func fetch(ctx context.Context, f *os.File, start, end int64) error {
	part, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(part, "GET", modelURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 206 || res.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", start, end, size) {
		return fmt.Errorf("잘못된 다운로드 구간 %d: %s", start, res.Status)
	}
	_, err = io.CopyN(io.NewOffsetWriter(f, start), res.Body, end-start+1)
	return err
}
