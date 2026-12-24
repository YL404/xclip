package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIFullLocalWorkflow(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "note")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "README.md"), []byte("# FocusState\n输入框焦点高亮"), 0o600); err != nil {
		t.Fatal(err)
	}
	library := filepath.Join(root, "library")
	var output bytes.Buffer
	err := run(context.Background(), []string{"add", "--home", library, source, "-t", "swiftui:SwiftUI 开发", "-s", "Focus handling in SwiftUI.", "--json"}, &output)
	if err != nil {
		t.Fatal(err)
	}
	if output.Len() == 0 {
		t.Fatal("add 没有输出")
	}
	var added struct {
		Entry struct {
			ID     string `json:"id"`
			Assets []struct {
				Path      string `json:"path"`
				LocalPath string `json:"local_path"`
			} `json:"assets"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(output.Bytes(), &added); err != nil {
		t.Fatalf("JSON 输出无效: %v\n%s", err, output.String())
	}
	if len(added.Entry.Assets) != 1 || added.Entry.Assets[0].Path != "README.md" {
		t.Fatalf("附件错误: %+v", added)
	}
	if _, err := os.Stat(added.Entry.Assets[0].LocalPath); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := run(context.Background(), []string{"search", "--home", library, "焦点", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "README.md") {
		t.Fatalf("检索没有返回附件定位: %s", output.String())
	}
	output.Reset()
	if err := run(context.Background(), []string{"show", "--home", library, added.Entry.ID[:8], "--asset", "README.md", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "输入框焦点高亮") {
		t.Fatalf("完整正文未返回: %s", output.String())
	}
	output.Reset()
	if err := run(context.Background(), []string{"update", "--home", library, added.Entry.ID[:8], "--describe", "README.md=焦点说明, 含逗号", "--json"}, &output); err != nil {
		t.Fatalf("说明含逗号时报错: %v", err)
	}
	output.Reset()
	if err := run(context.Background(), []string{"search", "--home", library, "含逗号", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "README.md") {
		t.Fatalf("说明未写入: %s", output.String())
	}
}

func TestParseIntermixedPreservesValues(t *testing.T) {
	var o options
	fs := newFlags("add", &o)
	metadataFlags(fs, &o)
	positionals, flags, err := parseIntermixed(fs, []string{"a directory", "-t", "swiftui:SwiftUI 开发", "-s", "A summary.", "--json"})
	if err != nil {
		t.Fatal(err)
	}
	if len(positionals) != 1 || positionals[0] != "a directory" || len(flags) != 5 {
		t.Fatalf("参数重排错误: positional=%q flags=%q", positionals, flags)
	}
	if err := fs.Parse(append(flags, positionals...)); err != nil {
		t.Fatal(err)
	}
	if len(o.tags) != 1 || o.summary != "A summary." || fs.Arg(0) != "a directory" {
		t.Fatalf("参数值错误: %+v, args=%q", o, fs.Args())
	}
}

func TestCLIPruneRemovesDeletedEntryBlobs(t *testing.T) {
	root := t.TempDir()
	library := filepath.Join(root, "library")
	source := filepath.Join(root, "note.md")
	if err := os.WriteFile(source, []byte("# 清理\n无引用附件"), 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := run(context.Background(), []string{"add", "--home", library, source, "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	var added struct {
		Entry struct {
			ID     string `json:"id"`
			Assets []struct {
				LocalPath string `json:"local_path"`
			} `json:"assets"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(output.Bytes(), &added); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"delete", "--home", library, added.Entry.ID[:8], "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := run(context.Background(), []string{"prune", "--home", library, "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	var pruned struct {
		Pruned int   `json:"pruned"`
		Bytes  int64 `json:"bytes"`
	}
	if err := json.Unmarshal(output.Bytes(), &pruned); err != nil {
		t.Fatalf("JSON 输出无效: %v\n%s", err, output.String())
	}
	if pruned.Pruned != 1 || pruned.Bytes <= 0 {
		t.Fatalf("清理结果错误: %+v", pruned)
	}
	if _, err := os.Stat(added.Entry.Assets[0].LocalPath); !os.IsNotExist(err) {
		t.Fatalf("附件文件仍在: %v", err)
	}
}

func TestCLIInspectAndSelectiveMediaAdd(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/post":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>架构分享</title></head><body><p>见第二张架构图</p><img src="/a.png"><img src="/b.png"></body></html>`))
		case "/a.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\na"))
		case "/b.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\nb"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	// inspect 不写库，输出 schema_version=2 和带序号的媒体清单。
	var output bytes.Buffer
	if err := run(context.Background(), []string{"inspect", server.URL + "/post", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	var inspected struct {
		SchemaVersion int `json:"schema_version"`
		Inspect       struct {
			Title string `json:"title"`
			Media []struct {
				Index int    `json:"index"`
				Name  string `json:"name"`
			} `json:"media"`
		} `json:"inspect"`
	}
	if err := json.Unmarshal(output.Bytes(), &inspected); err != nil {
		t.Fatalf("inspect JSON 无效: %v\n%s", err, output.String())
	}
	if inspected.SchemaVersion != 2 || len(inspected.Inspect.Media) != 2 || inspected.Inspect.Media[1].Index != 2 {
		t.Fatalf("inspect 返回错误: %+v", inspected)
	}

	// add --media 2 默认保留正文且只收第 2 张图。
	library := filepath.Join(t.TempDir(), "library")
	output.Reset()
	if err := run(context.Background(), []string{"add", "--home", library, server.URL + "/post", "--media", "2", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	var added struct {
		Entry struct {
			Source string `json:"source"`
			Assets []struct {
				Path string `json:"path"`
			} `json:"assets"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(output.Bytes(), &added); err != nil {
		t.Fatal(err)
	}
	if len(added.Entry.Assets) != 2 || added.Entry.Assets[0].Path != "content.md" || added.Entry.Assets[1].Path != "image-2.png" {
		t.Fatalf("--media 2 收录结果错误: %+v", added.Entry.Assets)
	}

	// add 图片直链 + --source 保留原帖溯源，且不会生成 content.md。
	output.Reset()
	if err := run(context.Background(), []string{"add", "--home", library, server.URL + "/b.png", "--source", "https://x.com/alice/status/100", "--json"}, &output); err != nil {
		t.Fatal(err)
	}
	added.Entry.Assets = nil
	if err := json.Unmarshal(output.Bytes(), &added); err != nil {
		t.Fatal(err)
	}
	if added.Entry.Source != "https://x.com/alice/status/100" || len(added.Entry.Assets) != 1 || added.Entry.Assets[0].Path != "b.png" {
		t.Fatalf("直链 + --source 结果错误: %+v", added.Entry)
	}

	// 非法参数组合应报错。
	localFile := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(localFile, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(context.Background(), []string{"add", "--home", library, localFile, "--media", "1"}, &output); err == nil {
		t.Fatal("本地文件使用 --media 应当报错")
	}
	if err := run(context.Background(), []string{"add", "--home", library, server.URL + "/post", "--media", "0"}, &output); err == nil {
		t.Fatal("--media 0 应当报错")
	}
}
