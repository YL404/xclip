package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebExtractionKeepsArticleAndImages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/article":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>Focus article</title>
				<meta name="description" content="A practical guide to focus borders."></head>
				<body><script>alert(1)</script><nav>Home</nav><h1>Focus</h1>
				<p>Use <code>@FocusState</code> for a visible border.</p>
				<img src="/image.png" onerror="alert(2)"></body></html>`))
		case "/image.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entry, err := store.ImportURL(context.Background(), server.URL+"/article", ImportURLOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Title != "Focus article" || entry.Source != server.URL+"/article" {
		t.Fatalf("网页元数据错误: %+v", entry)
	}
	if len(entry.Assets) != 2 {
		t.Fatalf("正文和图片都应保存: %+v", entry.Assets)
	}
	text, err := store.AssetText(context.Background(), entry.ID, "content.md")
	if err != nil || !strings.Contains(text, "@FocusState") {
		t.Fatalf("网页正文没有保存: %q %v", text, err)
	}
	if strings.Contains(text, "alert(1)") {
		t.Fatal("脚本内容不应进入正文")
	}
	results, err := store.Search(context.Background(), SearchOptions{Query: "visible border"})
	if err != nil || len(results) != 1 {
		t.Fatalf("网页正文不可检索: %+v %v", results, err)
	}
}

func TestFailedURLStillSavesSource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gone", http.StatusGone)
	}))
	defer server.Close()
	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	entry, err := store.ImportURL(context.Background(), server.URL, ImportURLOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Source != server.URL || len(entry.Assets) != 1 {
		t.Fatalf("失败时仍应保留来源链接: %+v", entry)
	}
	text, err := store.AssetText(context.Background(), entry.ID, "source-url.txt")
	if err != nil || !strings.Contains(text, server.URL) {
		t.Fatalf("来源链接不可读取: %q %v", text, err)
	}
}

func withMockFxTwitter(t *testing.T, server *httptest.Server) {
	t.Helper()
	originalClient := fetchHTTPClient
	fetchHTTPClient = server.Client()
	t.Cleanup(func() { fetchHTTPClient = originalClient })
	originalEndpoint := fxTwitterEndpoint
	fxTwitterEndpoint = func(ref xRef) string { return server.URL + "/2/status/" + ref.ID }
	t.Cleanup(func() { fxTwitterEndpoint = originalEndpoint })
}

func TestXPostWithoutTextStillSavesSourceAndMedia(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Errorf("请求缺少 User-Agent: %s", r.URL.Path)
		}
		switch r.URL.Path {
		case "/photo.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte("\xff\xd8\xff\xd9"))
		case "/2/status/123":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"status":{"type":"status","id":"123","text":"","author":{"screen_name":"simoomdesign","name":"Simoom"},"media":{"all":[{"type":"photo","url":"` + server.URL + `/photo.jpg","width":1200,"height":800}]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withMockFxTwitter(t, server)

	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	entry, err := store.ImportURL(context.Background(), "https://x.com/simoomdesign/status/123", ImportURLOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(entry.Assets) != 2 {
		t.Fatalf("来源链接和图片都应保存: %+v", entry.Assets)
	}
	text, err := store.AssetText(context.Background(), entry.ID, "content.md")
	if err != nil || !strings.Contains(text, entry.Source) {
		t.Fatalf("来源链接不可读取: %q %v", text, err)
	}
}

func TestXPostHandlelessPhotoURLAndSelectiveMedia(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/img1":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte("\xff\xd8\xff\xe0img1\xff\xd9"))
		case "/img2":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\nimg2"))
		case "/2/status/456":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"code":200,"status":{"type":"status","id":"456","text":"图 2 是系统架构图","author":{"screen_name":"Alice","name":"Alice"},"media":{"all":[{"type":"photo","url":"` + server.URL + `/img1?format=jpg&name=orig","width":800,"height":600,"altText":"cover"},{"type":"photo","url":"` + server.URL + `/img2?format=png&name=orig","width":1600,"height":900,"altText":"architecture diagram"}]}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withMockFxTwitter(t, server)

	// Inspect 应返回完整媒体清单，同时标出 URL 隐含选中的序号。
	inspected, err := InspectURL(context.Background(), "https://x.com/i/status/456/photo/2")
	if err != nil {
		t.Fatal(err)
	}
	if inspected.Kind != "x_post" || inspected.Source != "https://x.com/alice/status/456" {
		t.Fatalf("inspect 元数据错误: %+v", inspected)
	}
	if len(inspected.Media) != 2 || inspected.Media[1].Name != "photo-2.png" || inspected.Media[1].AltText != "architecture diagram" {
		t.Fatalf("inspect 媒体清单错误: %+v", inspected.Media)
	}
	if len(inspected.SelectedMedia) != 1 || inspected.SelectedMedia[0] != 2 {
		t.Fatalf("inspect 未识别 /photo/2: %+v", inspected.SelectedMedia)
	}

	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// 带 /photo/2 导入时默认保留正文且仅保存第 2 张图。
	entry, err := store.ImportURL(context.Background(), "https://x.com/i/status/456/photo/2", ImportURLOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(entry.Assets) != 2 || entry.Assets[0].Path != "content.md" || entry.Assets[1].Path != "photo-2.png" {
		t.Fatalf("应保留正文并只收第 2 张图: %+v", entry.Assets)
	}
	text, err := store.AssetText(context.Background(), entry.ID, "content.md")
	if err != nil || !strings.Contains(text, "系统架构图") {
		t.Fatalf("正文未保留: %q %v", text, err)
	}

	// --media-only + 显式 --media 1 应跳过正文，仅保存第 1 张图，并保留原帖 source。
	mediaOnly, err := store.ImportURL(context.Background(), "https://x.com/i/web/status/456/photo/2", ImportURLOptions{
		MediaIndices: []int{1},
		MediaOnly:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if mediaOnly.Source != "https://x.com/alice/status/456" || len(mediaOnly.Assets) != 1 || mediaOnly.Assets[0].Path != "photo-1.jpg" {
		t.Fatalf("media-only 结果错误: %+v", mediaOnly)
	}

	// 超出范围的序号必须明确报错。
	if _, err := store.ImportURL(context.Background(), "https://x.com/alice/status/456", ImportURLOptions{MediaIndices: []int{3}}); err == nil {
		t.Fatal("超出范围的媒体序号应当报错")
	}
}

func TestXArticleExtractionAndSelectiveMedia(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cover.jpg":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte("\xff\xd8\xff\xe0cover\xff\xd9"))
		case "/diagram.png":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\ndiagram"))
		case "/2/status/789":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"code": 200,
				"status": {
					"type": "status",
					"id": "789",
					"text": "",
					"author": {"screen_name": "devnotes", "name": "Dev Notes"},
					"article": {
						"id": "art1",
						"title": "SwiftUI 布局笔记",
						"preview_text": "预览摘要",
						"cover_media": {
							"media_id": "m_cover",
							"media_info": {
								"__typename": "ApiImage",
								"original_img_url": "` + server.URL + `/cover.jpg",
								"original_img_width": 1600,
								"original_img_height": 900
							}
						},
						"media_entities": [
							{
								"media_id": "m_diag",
								"media_info": {
									"__typename": "ApiImage",
									"original_img_url": "` + server.URL + `/diagram.png",
									"original_img_width": 1200,
									"original_img_height": 800,
									"ext_alt_text": "Layout pipeline"
								}
							}
						],
						"content": {
							"blocks": [
								{"key": "b1", "type": "header-two", "text": "核心机制"},
								{"key": "b2", "type": "unstyled", "text": "参考 官方文档 中的 @FocusState 说明", "entityRanges": [{"key": 0, "offset": 3, "length": 4}]},
								{"key": "b3", "type": "atomic", "text": " ", "entityRanges": [{"key": 1, "offset": 0, "length": 1}]},
								{"key": "b4", "type": "atomic", "text": " ", "entityRanges": [{"key": 2, "offset": 0, "length": 1}]}
							],
							"entityMap": [
								{"key": "0", "value": {"type": "LINK", "data": {"url": "https://example.com/docs"}}},
								{"key": "1", "value": {"type": "MEDIA", "data": {"mediaItems": [{"localMediaId": "l1", "mediaId": "m_diag"}]}}},
								{"key": "2", "value": {"type": "MARKDOWN", "data": {"markdown": "` + "```swift\\n@FocusState var focused: Bool\\n```" + `"}}}
							]
						}
					}
				}
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	withMockFxTwitter(t, server)

	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// 全量收录 X Article：正文 Markdown + 封面 + 文内插图均入库，且中英文/代码标识可检索。
	full, err := store.ImportURL(context.Background(), "https://x.com/devnotes/status/789", ImportURLOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if full.Title != "SwiftUI 布局笔记" || len(full.Assets) != 3 {
		t.Fatalf("X Article 收录结果错误: title=%q assets=%+v", full.Title, full.Assets)
	}
	md, err := store.AssetText(context.Background(), full.ID, "content.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# SwiftUI 布局笔记",
		"![SwiftUI 布局笔记](cover.jpg)",
		"## 核心机制",
		"[官方文档](https://example.com/docs)",
		"![Layout pipeline](photo-2.png)",
		"@FocusState var focused: Bool",
	} {
		if !strings.Contains(md, want) {
			t.Fatalf("文章 Markdown 缺少 %q:\n%s", want, md)
		}
	}
	for _, query := range []string{"核心机制", "FocusState", "布局"} {
		results, err := store.Search(context.Background(), SearchOptions{Query: query})
		if err != nil || len(results) != 1 {
			t.Fatalf("检索 %q 失败: %+v %v", query, results, err)
		}
	}

	// 只收录第 2 张媒体（插图）时：保留正文、只下载 photo-2.png，未下载的封面退回远端链接避免断链。
	partial, err := store.ImportURL(context.Background(), "https://x.com/devnotes/status/789", ImportURLOptions{MediaIndices: []int{2}})
	if err != nil {
		t.Fatal(err)
	}
	if len(partial.Assets) != 2 || partial.Assets[0].Path != "content.md" || partial.Assets[1].Path != "photo-2.png" {
		t.Fatalf("定向收录文章插图结果错误: %+v", partial.Assets)
	}
	partialMD, err := store.AssetText(context.Background(), partial.ID, "content.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(partialMD, "](photo-2.png)") || !strings.Contains(partialMD, server.URL+"/cover.jpg") {
		t.Fatalf("未选中图片应保留远端链接、选中图片使用本地链接:\n%s", partialMD)
	}
}

func TestDirectMediaURLImportsAsImageAsset(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/media/diagram" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("\x89PNG\r\n\x1a\n"))
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()

	imageURL := server.URL + "/media/diagram?format=png&name=orig"
	inspected, err := InspectURL(context.Background(), imageURL)
	if err != nil {
		t.Fatal(err)
	}
	if inspected.Kind != "media" || len(inspected.Media) != 1 || inspected.Media[0].Name != "diagram.png" {
		t.Fatalf("图片直链 inspect 错误: %+v", inspected)
	}

	store, err := Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	entry, err := store.ImportURL(context.Background(), imageURL, ImportURLOptions{
		Source: "https://x.com/alice/status/999",
	})
	if err != nil {
		t.Fatal(err)
	}
	if entry.Source != "https://x.com/alice/status/999" {
		t.Fatalf("来源链接未覆盖: %q", entry.Source)
	}
	if len(entry.Assets) != 1 || entry.Assets[0].Path != "diagram.png" || entry.Assets[0].Kind != "image" {
		t.Fatalf("图片直链不应存成文本附件: %+v", entry.Assets)
	}
}
