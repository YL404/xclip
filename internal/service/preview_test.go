package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/jpeg"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/YL404/xclip/internal/core"
)

func TestPreviewUsesOwnedVideoAndValidatesCache(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := filepath.Join(root, "demo.mp4")
	original := []byte("owned video bytes")
	if err := os.WriteFile(source, original, 0o600); err != nil {
		t.Fatal(err)
	}
	runtime := NewRuntime(filepath.Join(root, "library"))
	defer runtime.Close()
	library := runtime.Library()
	entry, err := library.Import(ctx, []string{source})
	if err != nil {
		t.Fatal(err)
	}
	asset := entry.Assets[0]
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	preview, err := library.Preview(ctx, asset.ID)
	if err != nil || preview.Poster {
		t.Fatalf("未生成缓存: %+v %v", preview, err)
	}
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 32, 18)), nil); err != nil {
		t.Fatal(err)
	}
	poster := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buffer.Bytes())
	for _, input := range []struct {
		id, poster string
		duration   float64
	}{
		{"../../outside", poster, 14}, {asset.ID, "data:image/svg+xml;base64,PHN2Zz4=", 14},
		{asset.ID, "data:image/jpeg;base64,invalid", 14}, {asset.ID, poster, math.NaN()},
		{asset.ID, poster, math.Inf(1)}, {asset.ID, poster, -1},
	} {
		if err := library.CachePreview(ctx, input.id, input.poster, input.duration); err == nil {
			t.Errorf("无效封面应被拒绝: %+v", input)
		}
	}
	if err := library.CachePreview(ctx, asset.ID, poster, 14); err != nil {
		t.Fatal(err)
	}
	preview, err = library.Preview(ctx, asset.ID)
	if err != nil || !preview.Poster || preview.Duration != 14 {
		t.Fatalf("缓存元数据: %+v %v", preview, err)
	}
	response := httptest.NewRecorder()
	MediaHandler(runtime).ServeHTTP(response, httptest.NewRequest("GET", "xclip-media://localhost/"+asset.ID+"?preview=1", nil))
	if response.Code != 200 || response.Header().Get("Content-Type") != "image/jpeg" || !bytes.Equal(response.Body.Bytes(), buffer.Bytes()) {
		t.Fatalf("封面资源读取失败: %d", response.Code)
	}
	owned, err := os.ReadFile(asset.LocalPath)
	if err != nil || !bytes.Equal(owned, original) {
		t.Fatalf("生成封面不能修改原件: %v", err)
	}
	response = httptest.NewRecorder()
	MediaHandler(runtime).ServeHTTP(response, httptest.NewRequest("GET", "xclip-media://localhost/unknown?preview=1", nil))
	if response.Code != 404 {
		t.Fatalf("未知附件不应暴露缓存: %d", response.Code)
	}
}

func TestQuickLookPreparesReadOnlyCopyWithOriginalName(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := filepath.Join(root, "spec.pdf")
	original := []byte("%PDF-1.7\nsample")
	if err := os.WriteFile(source, original, 0o600); err != nil {
		t.Fatal(err)
	}
	runtime := NewRuntime(filepath.Join(root, "library"))
	defer runtime.Close()
	entry, err := runtime.Library().Import(ctx, []string{source})
	if err != nil {
		t.Fatal(err)
	}
	asset := entry.Assets[0]

	if _, err := runtime.quickLookPath(ctx, "unknown"); err == nil {
		t.Fatal("未知附件不应生成 Quick Look 路径")
	}
	target, err := runtime.quickLookPath(ctx, asset.ID)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(target) != "spec.pdf" {
		t.Fatalf("应保留原始扩展名，实际为 %q", target)
	}
	got, err := os.ReadFile(target)
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("Quick Look 副本内容不一致: %v", err)
	}
	origInfo, err := os.Stat(asset.LocalPath)
	if err != nil {
		t.Fatal(err)
	}
	copyInfo, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(origInfo, copyInfo) {
		t.Fatal("Quick Look 副本不得与库内原件共享 inode")
	}
	if copyInfo.Mode().Perm()&0o222 != 0 {
		t.Fatalf("Quick Look 副本应为只读，实际权限 %o", copyInfo.Mode().Perm())
	}
	again, err := runtime.quickLookPath(ctx, asset.ID)
	if err != nil || again != target {
		t.Fatalf("重复请求应复用同一缓存路径: %q vs %q (%v)", again, target, err)
	}
}

func TestLibraryDBWatchHelpers(t *testing.T) {
	for _, name := range []string{"library.db", "library.db-wal", "library.db-journal", "library.db-shm"} {
		if !isLibraryDBFile(name) {
			t.Errorf("%s 应被识别为数据库文件", name)
		}
	}
	for _, name := range []string{"blobs", "cache/previews/a.jpg", "xclip.db", "notes.txt"} {
		if isLibraryDBFile(name) {
			t.Errorf("%s 不应被识别为数据库文件", name)
		}
	}

	ctx := context.Background()
	libRoot := filepath.Join(t.TempDir(), "library")
	runtime := NewRuntime(libRoot)
	defer runtime.Close()

	var last int64
	if runtime.checkDataVersion(ctx, &last) {
		t.Fatal("首次初始化版本号不应误报变更")
	}
	if runtime.checkDataVersion(ctx, &last) {
		t.Fatal("无外部写入时不应报告变更")
	}

	other, err := core.Open(ctx, libRoot)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if _, err := other.Import(ctx, core.Import{Title: "CLI 写入", Text: "hello", TextName: "note.md"}); err != nil {
		t.Fatal(err)
	}
	if !runtime.checkDataVersion(ctx, &last) {
		t.Fatal("其他连接提交后应检测到数据版本变化")
	}
	if runtime.checkDataVersion(ctx, &last) {
		t.Fatal("再次检查无新提交时不应重复触发")
	}
}
