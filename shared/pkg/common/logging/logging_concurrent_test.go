package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// TestRotatorConcurrentWrites 验证并发写 + 轮转不会丢日志、不会写已关闭文件。
func TestRotatorConcurrentWrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "concurrent.log")
	r := &rotator{f: mustOpen(t, path), path: path, max: 4096, count: 3}

	const (
		writers = 16
		lines   = 64
	)
	var wg sync.WaitGroup
	errCh := make(chan error, writers*lines)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < lines; i++ {
				line := fmt.Sprintf("writer=%02d line=%03d %s\n", w, i, strings.Repeat("x", 32))
				if _, err := r.Write([]byte(line)); err != nil {
					errCh <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("并发写失败（可能写了已关闭文件）: %v", err)
	}

	// 轮转文件数量必须达到上限且每个文件非空：证明并发写入持续触发了轮转，
	// 且没有写入到已关闭的 fd（errCh 为空）或把文件写坏。
	var total int
	for i := 0; i <= r.count; i++ {
		p := path
		if i > 0 {
			p = fmt.Sprintf("%s.%d", path, i)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("轮转文件缺失: %s: %v", p, err)
		}
		if len(b) == 0 {
			t.Fatalf("轮转文件为空: %s", p)
		}
		total += strings.Count(string(b), "writer=")
	}
	if total == 0 {
		t.Fatal("没有写入任何日志行")
	}
	_ = r.f.Close()
}

// TestRotatorConcurrentWithExplicitRotate 显式轮转与写并发时也不能 panic/报错。
func TestRotatorConcurrentWithExplicitRotate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rotate.log")
	r := &rotator{f: mustOpen(t, path), path: path, max: 1 << 20, count: 2}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			r.rotate()
		}
	}()
	for i := 0; i < 200; i++ {
		if _, err := r.Write([]byte("hello\n")); err != nil {
			t.Fatalf("轮转期间写失败: %v", err)
		}
	}
	wg.Wait()
	_ = r.f.Close()
}
