package uiapp

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/YL404/xclip/internal/core"
	"github.com/YL404/xclip/internal/service"
	"github.com/YL404/xclip/resources"
	"github.com/egoist/mygo/ui"
)

func seedLibrary(t *testing.T) (*service.Runtime, []core.Entry) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	rt := service.NewRuntime(filepath.Join(root, "lib"))
	t.Cleanup(rt.Close)

	store, err := core.Open(ctx, filepath.Join(root, "lib"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// 1. Markdown + Swift 代码组合目录（带图片）
	bundleDir := filepath.Join(root, "spring-sheet")
	if err := os.MkdirAll(bundleDir, 0o755); err != nil {
		t.Fatal(err)
	}
	md := "# 弹性抽屉交互笔记\n\n使用阻尼弹簧曲线处理手势释放后的惯性回弹，避免生硬线性收尾。\n\n## 实现要点\n\n- 松手速度传递给动画模型\n- 支持键盘 Esc 快速收起\n"
	code := "import SwiftUI\n\nstruct SpringSheet: View {\n    @State private var offset: CGFloat = 0\n    var body: some View {\n        RoundedRectangle(cornerRadius: 16)\n            .fill(.background)\n    }\n}\n"
	if err := os.WriteFile(filepath.Join(bundleDir, "README.md"), []byte(md), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundleDir, "SpringSheet.swift"), []byte(code), 0o600); err != nil {
		t.Fatal(err)
	}
	e1, err := store.Import(ctx, core.Import{
		Title:   "Arc UI multi-agent demo — one lead, four parallel workers 弹性抽屉交互与手势衔接",
		Summary: "Demonstrates velocity-preserving spring sheet transitions in SwiftUI with dismiss gestures.",
		Note:    "适合用在移动端详情面板与桌面端浮层。",
		Source:  "https://x.com/design/status/123456",
		Paths:   []string{bundleDir},
		Tags:    []string{"swiftui:苹果界面", "interaction:交互设计"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 2. 纯图片条目（待提炼：无摘要）
	imgPath := filepath.Join(root, "palette-grid.png")
	writeTestPNG(t, imgPath, 480, 300)
	e2, err := store.Import(ctx, core.Import{
		Title: "深色模式中性灰阶亮度阶梯参考",
		Paths: []string{imgPath},
		Tags:  []string{"color:色彩系统"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 3. 纯文档条目
	e3, err := store.Import(ctx, core.Import{
		Title:    "Go 并发工作池取消传播实践",
		Summary:  "Concise guide on structured concurrency and context cancellation in Go worker pools.",
		Text:     "# Go 并发工作池\n\n通过 errgroup 与带缓冲信号量限制并发解码任务数，防止内存尖刺。\n",
		TextName: "notes.md",
		Tags:     []string{"golang:Go 语言"},
	})
	if err != nil {
		t.Fatal(err)
	}

	return rt, []core.Entry{e1, e2, e3}
}

func writeTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(45 + (x*70)/w),
				G: uint8(65 + (y*60)/h),
				B: uint8(105 + ((x+y)*45)/(w+h)),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFormatAndAssetHelpers(t *testing.T) {
	if got := formatDuration(125); got != "2:05" {
		t.Fatalf("formatDuration(125) = %q, want 2:05", got)
	}
	if got := formatBytes(1536); got != "1.5 KB" {
		t.Fatalf("formatBytes(1536) = %q, want 1.5 KB", got)
	}
	if got := sourceLabel("https://x.com/user/status/1"); got != "来自 X" {
		t.Fatalf("sourceLabel = %q, want 来自 X", got)
	}
	assets := []core.Asset{
		{ID: "a1", Path: "docs/README.md", Kind: "text", Readable: true},
		{ID: "a2", Path: "docs/fig.png", Kind: "image"},
		{ID: "a3", Path: "secret.txt", Kind: "text"},
	}
	if resolved := resolveEntryAsset("fig.png", "docs/README.md", assets); resolved == nil || resolved.ID != "a2" {
		t.Fatalf("相对路径应解析到同目录附件，实际 %+v", resolved)
	}
	if resolved := resolveEntryAsset("../../etc/passwd", "docs/README.md", assets); resolved != nil {
		t.Fatalf("越界路径不得解析，实际 %+v", resolved)
	}
	if resolved := resolveEntryAsset("https://example.com/a.png", "docs/README.md", assets); resolved != nil {
		t.Fatalf("外链不得解析为本地附件，实际 %+v", resolved)
	}

	// 多文件组合标识
	if got := bundleBadgeText([]core.Asset{
		{ID: "a1", Path: "README.md", Kind: "text", Readable: true},
		{ID: "a2", Path: "SpringSheet.swift", Kind: "code", Readable: true},
	}); got != "2 文件 · 含代码" {
		t.Fatalf("bundleBadgeText = %q, want 2 文件 · 含代码", got)
	}
	if got := bundleBadgeText([]core.Asset{
		{ID: "i1", Path: "1.png", Kind: "image"},
		{ID: "i2", Path: "2.png", Kind: "image"},
	}); got != "" {
		t.Fatalf("纯多图不应重复生成组合徽标，实际 %q", got)
	}

	// 搜索高亮切分（中英混排、大小写不敏感）
	segs := splitHighlightSegments("SwiftUI 弹性抽屉 SpringSheet 交互", "swiftui 抽屉")
	var matched []string
	for _, seg := range segs {
		if seg.match {
			matched = append(matched, seg.text)
		}
	}
	if len(matched) != 2 || matched[0] != "SwiftUI" || matched[1] != "抽屉" {
		t.Fatalf("splitHighlightSegments 命中 = %v, want [SwiftUI 抽屉]", matched)
	}

	// 标签草稿解析
	drafts := parseTagDrafts("golang, motion:动效设计, badtag", []core.Tag{{Slug: "golang", Name: "Go 语言"}})
	if len(drafts) != 3 || !drafts[0].valid || !drafts[1].valid || drafts[2].valid {
		t.Fatalf("parseTagDrafts 结果异常: %+v", drafts)
	}
}

func TestBrowseScopeKindCountsAndViewSwitch(t *testing.T) {
	rt, _ := seedLibrary(t)
	app := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	if err := app.RefreshSync(context.Background()); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(app.View, 1280, 820)
	defer tt.Close()

	if !tt.HasText("3 条") {
		t.Fatalf("应展示 3 条内容，当前文本：%v", tt.Texts())
	}

	// 切换到“待提炼”（仅深色模式图片条目无摘要），验证类型筹码计数同步收敛为 1 条
	if err := tt.Click("待提炼"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("1 条") {
		t.Fatalf("待提炼应只剩 1 条，当前文本：%v", tt.Texts())
	}
	if got := len(app.scopedBeforeKind.Get()); got != 1 {
		t.Fatalf("scopedBeforeKind 应为 1，实际 %d", got)
	}

	// 回到全部内容并切换到列表视图
	if err := tt.Click("全部内容"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("列表"); err != nil {
		t.Fatal(err)
	}
	if app.viewIndex.Peek() != 1 {
		t.Fatalf("viewIndex 应为 1（列表），实际 %d", app.viewIndex.Peek())
	}

	// 验证标签筛选
	if err := tt.Click("苹果界面"); err != nil {
		t.Fatal(err)
	}
	if got := len(app.visibleEntries.Get()); got != 1 {
		t.Fatalf("按苹果界面标签筛选后应为 1 条，实际 %d", got)
	}

	assertNoOwnUntracked(t, tt)
}

func TestReaderEditAndDeleteFlow(t *testing.T) {
	rt, entries := seedLibrary(t)
	app := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	if err := app.RefreshSync(context.Background()); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(app.View, 1280, 820)
	defer tt.Close()

	// 同步打开包含 Markdown + Swift 代码的条目
	if err := app.OpenEntrySync(context.Background(), entries[0].ID); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)

	if !tt.HasText("Arc UI multi-agent demo — one lead, four parallel workers 弹性抽屉交互与手势衔接") {
		t.Fatalf("阅读器应展示条目标题")
	}

	// 验证文档+代码条目不重复生成冗余“概览”Tab，且右侧信息栏默认展示备注与摘要
	tabs := readerTabsFor(entries[0])
	if len(tabs) != 3 || tabs[0].tab != TabDocument || tabs[1].tab != TabCode || tabs[2].tab != TabFiles {
		t.Fatalf("文档+代码条目 Tab 应为 [文档, 代码, 文件]，实际 %+v", tabs)
	}
	if !tt.HasText("适合用在移动端详情面板与桌面端浮层。") {
		t.Fatalf("文档阅读时右侧信息栏应直接展示个人备注")
	}
	if err := tt.Click("显示或隐藏信息栏"); err != nil {
		t.Fatal(err)
	}
	if app.inspectorOpen.Peek() {
		t.Fatalf("点击信息栏开关后应收起右侧信息栏")
	}
	app.ToggleInspector()

	// 切换到代码与文件标签页
	if err := tt.Click("代码"); err != nil {
		b, ok := tt.Find("代码")
		t.Fatalf("点击代码标签失败: %v (found=%v bounds=%+v)", err, ok, b)
	}
	if app.readerTab.Peek() != TabCode {
		t.Fatalf("应切到代码标签页，实际 %q", app.readerTab.Peek())
	}
	if err := tt.Click("文件"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("SpringSheet.swift") {
		t.Fatalf("文件页应列出 SpringSheet.swift")
	}

	// 打开编辑对话框并保存修改
	if err := tt.Click("编辑内容"); err != nil {
		t.Fatal(err)
	}
	if app.editTarget.Peek() == nil {
		t.Fatal("点击编辑后应打开编辑对话框")
	}
	if err := tt.Click("关闭编辑"); err != nil {
		t.Fatal(err)
	}

	// 关闭阅读器并删除第二条内容
	if err := tt.Click("关闭阅读"); err != nil {
		t.Fatal(err)
	}
	app.RequestDeleteEntry(entries[1])
	tt.Advance(500 * time.Millisecond)
	if err := tt.Click("删除条目"); err != nil {
		t.Fatal(err)
	}
	if err := app.RefreshSync(context.Background()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	if got := len(app.catalog.Peek()); got != 2 {
		t.Fatalf("删除后应剩 2 条内容，实际 %d", got)
	}

	assertNoOwnUntracked(t, tt)
}

func TestFullscreenOverlaysAvoidTrafficLights(t *testing.T) {
	rt, entries := seedLibrary(t)
	app := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	if err := app.RefreshSync(context.Background()); err != nil {
		t.Fatal(err)
	}

	tt := ui.NewTester(app.View, 1280, 820)
	defer tt.Close()
	tt.SetTitleBar(ui.TitleBar{Height: titleBarHeight, Left: 70})

	// 打开纯图片条目并展开全屏阅读器
	if err := app.OpenEntrySync(context.Background(), entries[1].ID); err != nil {
		t.Fatal(err)
	}
	app.readerExpanded.Set(true)
	tt.Advance(200 * time.Millisecond)

	crumbBounds, ok := tt.Find("内容库")
	if !ok {
		t.Fatalf("展开阅读器后应找到顶部面包屑")
	}
	if crumbBounds.X < 70+12 {
		t.Fatalf("展开阅读器顶栏左侧未避开红绿灯：X=%.1f, want >= 82", crumbBounds.X)
	}

	// 打开查看大图浮层
	app.lightboxIndex.Set(0)
	app.lightboxOpen.Set(true)
	tt.Advance(200 * time.Millisecond)

	titleBounds, ok := tt.Find("palette-grid.png  (1 / 1)")
	if !ok {
		t.Fatalf("查看大图应展示文件名，当前文本：%v", tt.Texts())
	}
	if titleBounds.X < 70+12 {
		t.Fatalf("查看大图顶栏文件名未避开红绿灯：X=%.1f, want >= 82", titleBounds.X)
	}

	assertNoOwnUntracked(t, tt)
}

func assertNoOwnUntracked(t *testing.T, tt *ui.Tester) {
	t.Helper()
	var own []string
	for _, loc := range tt.Untracked() {
		if !filepath.IsAbs(loc) || !containsPathSegment(loc, "plugins/sfsymbols") {
			own = append(own, loc)
		}
	}
	if len(own) > 0 {
		t.Fatalf("检测到未追踪信号读取：%v", own)
	}
}

func containsPathSegment(p, sub string) bool {
	return len(p) >= len(sub) && bytes.Contains([]byte(filepath.ToSlash(p)), []byte(sub))
}

func TestRenderVisualSnapshots(t *testing.T) {
	dir := os.Getenv("XCLIP_SNAPSHOT_DIR")
	if dir == "" {
		t.Skip("set XCLIP_SNAPSHOT_DIR to capture UI snapshots")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	save := func(name string, img *image.RGBA) {
		t.Helper()
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
	}

	rt, entries := seedLibrary(t)

	// 1. 浅色网格视图
	appLight := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appLight.RefreshSync(context.Background())
	appLight.media.PreloadImageSync(entries[1].Assets[0], 640)
	save("01-light-grid.png", ui.Render(appLight.View, 1360, 860, 2))

	// 2. 浅色列表视图
	appList := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appList.RefreshSync(context.Background())
	appList.media.PreloadImageSync(entries[1].Assets[0], 320)
	appList.viewIndex.Set(1)
	save("02-light-list.png", ui.Render(appList.View, 1360, 860, 2))

	// 3. 深色网格视图
	appDark := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appDark.RefreshSync(context.Background())
	appDark.media.PreloadImageSync(entries[1].Assets[0], 640)
	save("03-dark-grid.png", ui.Render(func() {
		ui.Current().SetTheme(NewDarkTheme())
		appDark.View()
		ui.Current().SetTheme(NewDarkTheme())
	}, 1360, 860, 2))

	// 4. 阅读器（文档视图）
	appReader := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appReader.RefreshSync(context.Background())
	_ = appReader.OpenEntrySync(context.Background(), entries[0].ID)
	save("04-reader-doc.png", ui.Render(appReader.View, 1360, 860, 2))

	// 5. 阅读器（代码视图）
	appCode := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appCode.RefreshSync(context.Background())
	_ = appCode.OpenEntrySync(context.Background(), entries[0].ID)
	appCode.SelectReaderTab(TabCode)
	save("05-reader-code.png", ui.Render(appCode.View, 1360, 860, 2))

	// 6. 编辑弹窗
	appEdit := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appEdit.RefreshSync(context.Background())
	cp := entries[0]
	appEdit.editTarget.Set(&cp)
	save("06-edit-dialog.png", ui.Render(appEdit.View, 1360, 860, 2))

	// 7. 深色阅读器（文档 + 右侧信息栏）
	appDarkReader := New(Options{Runtime: rt, Prefs: NewMemoryPrefs(), BrandIcon: resources.IconPNG})
	_ = appDarkReader.RefreshSync(context.Background())
	_ = appDarkReader.OpenEntrySync(context.Background(), entries[0].ID)
	save("07-dark-reader-doc.png", ui.Render(func() {
		ui.Current().SetTheme(NewDarkTheme())
		appDarkReader.View()
		ui.Current().SetTheme(NewDarkTheme())
	}, 1360, 860, 2))
}
