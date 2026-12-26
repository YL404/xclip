package uiapp

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/YL404/xclip/internal/core"
	"github.com/YL404/xclip/internal/service"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/preferences"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// Prefs 抽象界面偏好持久化，便于单元测试使用内存实现。
type Prefs interface {
	Get(key string, dst any) bool
	Set(key string, val any) error
}

type systemPrefs struct{}

func (systemPrefs) Get(key string, dst any) bool { return preferences.Get(key, dst) }
func (systemPrefs) Set(key string, val any) error {
	return preferences.Set(key, val)
}

// MemoryPrefs 用于单元测试的纯内存偏好存储。
type MemoryPrefs struct {
	mu   sync.Mutex
	data map[string][]byte
}

func NewMemoryPrefs() *MemoryPrefs {
	return &MemoryPrefs{data: make(map[string][]byte)}
}

func (m *MemoryPrefs) Get(key string, dst any) bool {
	m.mu.Lock()
	raw, ok := m.data[key]
	m.mu.Unlock()
	if !ok {
		return false
	}
	return json.Unmarshal(raw, dst) == nil
}

func (m *MemoryPrefs) Set(key string, val any) error {
	raw, err := json.Marshal(val)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.data[key] = raw
	m.mu.Unlock()
	return nil
}

type BrowseScope string

const (
	ScopeAll     BrowseScope = "all"
	ScopeRecent  BrowseScope = "recent"
	ScopePending BrowseScope = "pending"
)

type SortMode string

const (
	SortNew    SortMode = "new"
	SortOld    SortMode = "old"
	SortTitle  SortMode = "title"
	SortViewed SortMode = "viewed"
)

type ReaderTab string

const (
	TabOverview ReaderTab = "overview"
	TabDocument ReaderTab = "document"
	TabCode     ReaderTab = "code"
	TabFiles    ReaderTab = "files"
)

// App 持有 XClip 原生界面的全部响应式状态与操作。
type App struct {
	rt    *service.Runtime
	lib   *service.Library
	prefs Prefs
	media *MediaCache

	win       *mygo.Window
	uiCtx     *ui.Context
	brandIcon *ui.Bitmap

	// 数据源
	catalog       *ui.Signal[[]core.SearchResult]
	searchResults *ui.Signal[[]core.SearchResult]
	tags          *ui.Signal[[]core.Tag]
	catalogLoaded *ui.Signal[bool]
	loadErr       *ui.Signal[string]

	// 检索与筛选
	searchInput  *ui.Signal[string]
	query        *ui.Signal[string]
	scope        *ui.Signal[BrowseScope]
	selectedTags *ui.Signal[[]string]
	kind         *ui.Signal[string]
	sortMode     *ui.Signal[string] // SortMode 字符串，便于直接绑定 ui.SelectNamed
	viewIndex    *ui.Signal[int]    // 0=网格, 1=列表（便于直接绑定 ui.Segmented）
	savedView    int

	// 界面偏好
	themeMode        *ui.Signal[ThemeMode]
	sidebarCollapsed *ui.Signal[bool]
	inspectorOpen    *ui.Signal[bool]
	tagsExpanded     *ui.Signal[bool]
	history          *ui.Signal[[]string]
	playbackMu       sync.Mutex
	playback         map[string]float64

	// 选中与交互反馈
	selectedID *ui.Signal[string]
	dragOver   *ui.Signal[bool]
	importing  *ui.Signal[bool]

	// 派生视图数据
	scopedBeforeKind *ui.Memo[[]core.SearchResult]
	visibleEntries   *ui.Memo[[]core.SearchResult]

	// 阅读器状态
	readerOpen     *ui.Signal[bool]
	readerLoading  *ui.Signal[bool]
	readerErr      *ui.Signal[string]
	readerEntry    *ui.Signal[*core.Entry]
	readerAssetID  *ui.Signal[string]
	readerTab      *ui.Signal[ReaderTab]
	readerCompare  *ui.Signal[bool]
	readerHitLine  *ui.Signal[int]
	readerAutoplay *ui.Signal[bool]
	readerQueue    *ui.Signal[[]string]
	readerExpanded *ui.Signal[bool]

	// 子弹窗与命令面板
	lightboxOpen  *ui.Signal[bool]
	lightboxIndex *ui.Signal[int]
	editTarget    *ui.Signal[*core.Entry]
	deleteTarget  *ui.Signal[*core.Entry]
	helpOpen      *ui.Signal[bool]
	palette       *command.State

	// 引用与异步序控
	searchField ui.Element
	refreshSeq  atomic.Int64
	searchSeq   atomic.Int64
	readerSeq   atomic.Int64
	debounceEnd func()
	unsubWatch  func()
}

// Options 配置 App 初始化参数。
type Options struct {
	Runtime   *service.Runtime
	Prefs     Prefs
	BrandIcon []byte
}

func New(opts Options) *App {
	prefs := opts.Prefs
	if prefs == nil {
		prefs = systemPrefs{}
	}
	var iconSrc *ui.Bitmap
	if len(opts.BrandIcon) > 0 {
		if bmp, err := ui.DecodeBitmapScaled(opts.BrandIcon, 96); err == nil {
			iconSrc = bmp
		}
	}

	// 读取持久化偏好
	savedTheme := ThemeSystem
	var themeStr string
	if prefs.Get("theme", &themeStr) {
		switch ThemeMode(themeStr) {
		case ThemeLight, ThemeDark, ThemeSystem:
			savedTheme = ThemeMode(themeStr)
		}
	}
	savedViewIdx := 0
	var viewStr string
	if prefs.Get("view", &viewStr) && viewStr == "list" {
		savedViewIdx = 1
	}
	var tagsExpanded bool
	prefs.Get("tagsExpanded", &tagsExpanded)
	var sidebarCollapsed bool
	prefs.Get("sidebarCollapsed", &sidebarCollapsed)
	inspectorOpen := true
	prefs.Get("inspectorOpen", &inspectorOpen)
	var history []string
	prefs.Get("history", &history)
	playback := make(map[string]float64)
	prefs.Get("playback", &playback)

	a := &App{
		rt:               opts.Runtime,
		lib:              opts.Runtime.Library(),
		prefs:            prefs,
		media:            NewMediaCache(opts.Runtime),
		brandIcon:        iconSrc,
		catalog:          ui.NewSignalFunc[[]core.SearchResult](nil, nil),
		searchResults:    ui.NewSignalFunc[[]core.SearchResult](nil, nil),
		tags:             ui.NewSignalFunc[[]core.Tag](nil, nil),
		catalogLoaded:    ui.NewSignal(false),
		loadErr:          ui.NewSignal(""),
		searchInput:      ui.NewSignal(""),
		query:            ui.NewSignal(""),
		scope:            ui.NewSignal(ScopeAll),
		selectedTags:     ui.NewSignalFunc[[]string](nil, slices.Equal[[]string]),
		kind:             ui.NewSignal(""),
		sortMode:         ui.NewSignal(string(SortNew)),
		viewIndex:        ui.NewSignal(savedViewIdx),
		savedView:        savedViewIdx,
		themeMode:        ui.NewSignal(savedTheme),
		sidebarCollapsed: ui.NewSignal(sidebarCollapsed),
		inspectorOpen:    ui.NewSignal(inspectorOpen),
		tagsExpanded:     ui.NewSignal(tagsExpanded),
		history:          ui.NewSignalFunc(history, slices.Equal[[]string]),
		playback:         playback,
		selectedID:       ui.NewSignal(""),
		dragOver:         ui.NewSignal(false),
		importing:        ui.NewSignal(false),
		readerOpen:       ui.NewSignal(false),
		readerLoading:    ui.NewSignal(false),
		readerErr:        ui.NewSignal(""),
		readerEntry:      ui.NewSignal[*core.Entry](nil),
		readerAssetID:    ui.NewSignal(""),
		readerTab:        ui.NewSignal(TabOverview),
		readerCompare:    ui.NewSignal(false),
		readerHitLine:    ui.NewSignal(0),
		readerAutoplay:   ui.NewSignal(false),
		readerQueue:      ui.NewSignalFunc[[]string](nil, slices.Equal[[]string]),
		readerExpanded:   ui.NewSignal(false),
		lightboxOpen:     ui.NewSignal(false),
		lightboxIndex:    ui.NewSignal(0),
		editTarget:       ui.NewSignal[*core.Entry](nil),
		deleteTarget:     ui.NewSignal[*core.Entry](nil),
		helpOpen:         ui.NewSignal(false),
		palette:          command.NewState(),
	}

	// 先按 scope 与标签过滤（不包含 kind），确保类型筛选筹码计数与当前范围和搜索结果完全一致。
	a.scopedBeforeKind = ui.NewMemoFunc(func() []core.SearchResult {
		q := a.query.Get()
		var base []core.SearchResult
		if q != "" {
			base = a.searchResults.Get()
		} else {
			base = a.catalog.Get()
		}
		sc := a.scope.Get()
		selTags := a.selectedTags.Get()
		hist := a.history.Get()

		histSet := make(map[string]struct{}, len(hist))
		if sc == ScopeRecent {
			for _, id := range hist {
				histSet[id] = struct{}{}
			}
		}

		out := make([]core.SearchResult, 0, len(base))
		for _, entry := range base {
			if sc == ScopeRecent {
				if _, ok := histSet[entry.ID]; !ok {
					continue
				}
			}
			if sc == ScopePending && strings.TrimSpace(entry.Summary) != "" {
				continue
			}
			if len(selTags) > 0 && !hasAllTags(entry.Tags, selTags) {
				continue
			}
			out = append(out, entry)
		}
		return out
	}, nil)

	a.visibleEntries = ui.NewMemoFunc(func() []core.SearchResult {
		base := a.scopedBeforeKind.Get()
		k := a.kind.Get()
		sm := SortMode(a.sortMode.Get())
		hist := a.history.Get()

		out := make([]core.SearchResult, 0, len(base))
		for _, entry := range base {
			if k != "" && !hasAssetKind(entry.Assets, k) {
				continue
			}
			out = append(out, entry)
		}

		histIndex := make(map[string]int, len(hist))
		if sm == SortViewed {
			for i, id := range hist {
				histIndex[id] = i
			}
		}

		slices.SortStableFunc(out, func(x, y core.SearchResult) int {
			switch sm {
			case SortTitle:
				return strings.Compare(strings.ToLower(x.Title), strings.ToLower(y.Title))
			case SortViewed:
				ix, okX := histIndex[x.ID]
				iy, okY := histIndex[y.ID]
				if !okX {
					ix = 1 << 20
				}
				if !okY {
					iy = 1 << 20
				}
				if ix != iy {
					return ix - iy
				}
				return y.CreatedAt.Compare(x.CreatedAt)
			case SortOld:
				return x.CreatedAt.Compare(y.CreatedAt)
			default:
				return y.CreatedAt.Compare(x.CreatedAt)
			}
		})
		return out
	}, nil)

	return a
}

// AttachWindow 绑定主窗口实例以便触发原生对话框、系统分享、进度条与拖出文件。
func (a *App) AttachWindow(win *mygo.Window) {
	a.win = win
}

func (a *App) SetThemeMode(mode ThemeMode) {
	a.themeMode.Set(mode)
	_ = a.prefs.Set("theme", string(mode))
	_ = a.lib.SetTheme(string(mode))
}

func (a *App) CycleThemeMode() {
	next := a.themeMode.Peek().Next()
	a.SetThemeMode(next)
	a.toast("外观已切换为" + next.Label())
}

func (a *App) ApplySavedTheme() {
	_ = a.lib.SetTheme(string(a.themeMode.Peek()))
}

func (a *App) ToggleSidebar() {
	next := !a.sidebarCollapsed.Peek()
	a.sidebarCollapsed.Set(next)
	_ = a.prefs.Set("sidebarCollapsed", next)
}

func (a *App) ToggleInspector() {
	next := !a.inspectorOpen.Peek()
	a.inspectorOpen.Set(next)
	_ = a.prefs.Set("inspectorOpen", next)
}

func (a *App) ToggleTagsExpanded() {
	next := !a.tagsExpanded.Peek()
	a.tagsExpanded.Set(next)
	_ = a.prefs.Set("tagsExpanded", next)
}

func (a *App) SetViewIndex(idx int) {
	if idx != 0 && idx != 1 {
		return
	}
	a.viewIndex.Set(idx)
	if a.query.Peek() == "" {
		a.savedView = idx
		if idx == 1 {
			_ = a.prefs.Set("view", "list")
		} else {
			_ = a.prefs.Set("view", "grid")
		}
	}
}

func (a *App) tagName(slug string) string {
	for _, t := range a.tags.Get() {
		if t.Slug == slug {
			return t.Name
		}
	}
	return slug
}

func (a *App) tagNamePeek(slug string) string {
	for _, t := range a.tags.Peek() {
		if t.Slug == slug {
			return t.Name
		}
	}
	return slug
}

func (a *App) toast(msg string) {
	if a.uiCtx != nil && msg != "" {
		a.uiCtx.Toast(msg)
	}
}

func (a *App) Refresh(syncReader bool) {
	seq := a.refreshSeq.Add(1)
	go func() {
		ctx := context.Background()
		rawTags, tagErr := a.lib.Tags(ctx)
		rawCatalog, catErr := a.lib.Search(ctx, "", nil, "")
		postUI(a.uiCtx, func() {
			if a.refreshSeq.Load() != seq {
				return
			}
			if tagErr != nil || catErr != nil {
				err := tagErr
				if err == nil {
					err = catErr
				}
				a.catalogLoaded.Set(true)
				a.loadErr.Set(err.Error())
				return
			}
			slices.SortStableFunc(rawTags, func(x, y core.Tag) int {
				if x.Count != y.Count {
					return y.Count - x.Count
				}
				return strings.Compare(x.Name, y.Name)
			})
			a.tags.Set(rawTags)
			a.catalog.Set(rawCatalog)
			a.catalogLoaded.Set(true)
			a.loadErr.Set("")

			if q := a.query.Peek(); q != "" {
				a.runSearch(q)
			}
			if syncReader && a.readerOpen.Peek() {
				if cur := a.readerEntry.Peek(); cur != nil {
					a.reloadReaderEntry(cur.ID)
				}
			}
		})
	}()
}

// RefreshSync 供无头测试同步加载目录，避免等待后台 goroutine。
func (a *App) RefreshSync(ctx context.Context) error {
	rawTags, err := a.lib.Tags(ctx)
	if err != nil {
		a.catalogLoaded.Set(true)
		a.loadErr.Set(err.Error())
		return err
	}
	rawCatalog, err := a.lib.Search(ctx, "", nil, "")
	if err != nil {
		a.catalogLoaded.Set(true)
		a.loadErr.Set(err.Error())
		return err
	}
	slices.SortStableFunc(rawTags, func(x, y core.Tag) int {
		if x.Count != y.Count {
			return y.Count - x.Count
		}
		return strings.Compare(x.Name, y.Name)
	})
	a.tags.Set(rawTags)
	a.catalog.Set(rawCatalog)
	a.catalogLoaded.Set(true)
	a.loadErr.Set("")
	return nil
}

func (a *App) reloadReaderEntry(entryID string) {
	go func() {
		fresh, err := a.lib.Get(context.Background(), entryID)
		if err != nil {
			return
		}
		postUI(a.uiCtx, func() {
			cur := a.readerEntry.Peek()
			if !a.readerOpen.Peek() || cur == nil || cur.ID != entryID {
				return
			}
			cp := fresh
			a.readerEntry.Set(&cp)
			if findAsset(fresh.Assets, a.readerAssetID.Peek()) == nil {
				if p := primaryAsset(fresh.Assets); p != nil {
					a.readerAssetID.Set(p.ID)
				} else {
					a.readerAssetID.Set("")
				}
			}
		})
	}()
}

func (a *App) onSearchInputChanged(val string) {
	if a.debounceEnd != nil {
		a.debounceEnd()
		a.debounceEnd = nil
	}
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		a.applyQuery("")
		return
	}
	if a.uiCtx != nil {
		a.debounceEnd = a.uiCtx.After(150*time.Millisecond, func() {
			a.applyQuery(strings.TrimSpace(a.searchInput.Peek()))
		})
	} else {
		a.applyQuery(trimmed)
	}
}

func (a *App) applyQuery(q string) {
	prev := a.query.Peek()
	a.query.Set(q)
	if q == "" {
		a.searchSeq.Add(1)
		a.searchResults.Set(nil)
		if prev != "" {
			a.viewIndex.Set(a.savedView)
		}
		return
	}
	// 进入关键词检索时自动切到列表视图以便阅读命中片段，离开后恢复用户偏好。
	if prev == "" {
		a.viewIndex.Set(1)
	}
	a.runSearch(q)
}

func (a *App) runSearch(q string) {
	seq := a.searchSeq.Add(1)
	go func() {
		found, err := a.lib.Search(context.Background(), q, nil, "")
		postUI(a.uiCtx, func() {
			if a.searchSeq.Load() != seq {
				return
			}
			if err != nil {
				a.loadErr.Set(err.Error())
				return
			}
			a.loadErr.Set("")
			a.searchResults.Set(found)
		})
	}()
}

func (a *App) ClearSearch() {
	if a.debounceEnd != nil {
		a.debounceEnd()
		a.debounceEnd = nil
	}
	a.searchInput.Set("")
	a.applyQuery("")
}

func (a *App) ResetBrowse() {
	a.ClearSearch()
	a.scope.Set(ScopeAll)
	a.selectedTags.Set(nil)
	a.kind.Set("")
	a.sortMode.Set(string(SortNew))
}

func (a *App) SelectScope(sc BrowseScope) {
	a.ClearSearch()
	a.scope.Set(sc)
	a.selectedTags.Set(nil)
	a.kind.Set("")
	if sc == ScopeRecent {
		a.sortMode.Set(string(SortViewed))
	} else {
		a.sortMode.Set(string(SortNew))
	}
}

func (a *App) ToggleTag(slug string) {
	cur := a.selectedTags.Peek()
	next := make([]string, 0, len(cur)+1)
	found := false
	for _, s := range cur {
		if s == slug {
			found = true
			continue
		}
		next = append(next, s)
	}
	if !found {
		next = append(next, slug)
	}
	a.selectedTags.Set(next)
	a.scope.Set(ScopeAll)
	if a.sortMode.Peek() == string(SortViewed) {
		a.sortMode.Set(string(SortNew))
	}
}

func (a *App) OpenEntry(id string, autoplay bool) {
	if id == "" {
		return
	}
	seq := a.readerSeq.Add(1)
	wasOpen := a.readerOpen.Peek()
	if !wasOpen {
		entries := a.visibleEntries.Get()
		queue := make([]string, len(entries))
		for i, e := range entries {
			queue[i] = e.ID
		}
		a.readerQueue.Set(queue)
	}
	a.selectedID.Set(id)
	a.readerOpen.Set(true)
	a.readerLoading.Set(true)
	a.readerErr.Set("")

	q := a.query.Peek()
	var matchedResult *core.SearchResult
	if q != "" {
		for _, item := range a.visibleEntries.Get() {
			if item.ID == id {
				cp := item
				matchedResult = &cp
				break
			}
		}
	}

	go func() {
		entry, err := a.lib.Get(context.Background(), id)
		postUI(a.uiCtx, func() {
			if a.readerSeq.Load() != seq || !a.readerOpen.Peek() {
				return
			}
			if err != nil {
				a.readerLoading.Set(false)
				a.readerErr.Set(err.Error())
				return
			}
			a.applyOpenedEntry(entry, matchedResult, autoplay)
		})
	}()
}

// OpenEntrySync 供测试同步打开条目阅读器。
func (a *App) OpenEntrySync(ctx context.Context, id string) error {
	entry, err := a.lib.Get(ctx, id)
	if err != nil {
		return err
	}
	entries := a.visibleEntries.Get()
	queue := make([]string, len(entries))
	for i, e := range entries {
		queue[i] = e.ID
	}
	a.readerQueue.Set(queue)
	a.readerOpen.Set(true)
	a.applyOpenedEntry(entry, nil, false)
	return nil
}

func (a *App) applyOpenedEntry(entry core.Entry, matchedResult *core.SearchResult, autoplay bool) {
	var match *core.Match
	if !autoplay && matchedResult != nil {
		match = firstMatch(*matchedResult)
	}
	var target *core.Asset
	if match != nil && match.AssetID != "" {
		target = findAsset(entry.Assets, match.AssetID)
	}
	if target == nil {
		target = primaryAsset(entry.Assets)
	}
	a.recordHistory(entry.ID)

	cp := entry
	a.readerLoading.Set(false)
	a.readerErr.Set("")
	a.readerEntry.Set(&cp)
	if target != nil {
		a.readerAssetID.Set(target.ID)
	} else {
		a.readerAssetID.Set("")
	}
	a.readerTab.Set(initialTabFor(target))
	a.readerCompare.Set(false)
	if match != nil {
		a.readerHitLine.Set(match.Line)
	} else {
		a.readerHitLine.Set(0)
	}
	a.readerAutoplay.Set(autoplay)
}

func initialTabFor(asset *core.Asset) ReaderTab {
	if asset == nil {
		return TabFiles
	}
	if asset.Kind == "code" && asset.Readable {
		return TabCode
	}
	if asset.Kind == "text" && asset.Readable {
		return TabDocument
	}
	if isMediaKind(asset.Kind) {
		return TabOverview
	}
	return TabFiles
}

func isMediaKind(kind string) bool {
	return kind == "image" || kind == "video" || kind == "audio"
}

type readerTabSpec struct {
	tab   ReaderTab
	label string
	count int
}

// readerTabsFor 仅生成条目真正拥有独立内容的视图标签，避免“概览”与文档/代码页重复。
func readerTabsFor(entry core.Entry) []readerTabSpec {
	docs := filterReadableAssets(entry.Assets, "text")
	codes := filterReadableAssets(entry.Assets, "code")
	mediaCount := 0
	for _, item := range entry.Assets {
		if isMediaKind(item.Kind) {
			mediaCount++
		}
	}

	tabs := make([]readerTabSpec, 0, 4)
	if mediaCount > 0 {
		label := "媒体"
		count := 0
		if mediaCount > 1 {
			count = mediaCount
		}
		tabs = append(tabs, readerTabSpec{tab: TabOverview, label: label, count: count})
	}
	if len(docs) > 0 {
		label := "文档"
		count := 0
		if len(docs) > 1 {
			count = len(docs)
		}
		tabs = append(tabs, readerTabSpec{tab: TabDocument, label: label, count: count})
	}
	if len(codes) > 0 {
		tabs = append(tabs, readerTabSpec{tab: TabCode, label: "代码", count: len(codes)})
	}
	tabs = append(tabs, readerTabSpec{tab: TabFiles, label: "文件", count: len(entry.Assets)})
	return tabs
}

func (a *App) recordHistory(entryID string) {
	cur := a.history.Peek()
	next := make([]string, 0, min(len(cur)+1, 300))
	next = append(next, entryID)
	for _, item := range cur {
		if item != entryID && len(next) < 300 {
			next = append(next, item)
		}
	}
	a.history.Set(next)
	_ = a.prefs.Set("history", next)
}

func (a *App) CloseReader() {
	a.readerSeq.Add(1)
	a.lightboxOpen.Set(false)
	a.editTarget.Set(nil)
	a.readerOpen.Set(false)
	a.readerLoading.Set(false)
	a.readerAutoplay.Set(false)
}

func (a *App) NavigateReader(delta int) {
	entry := a.readerEntry.Peek()
	if entry == nil {
		return
	}
	queue := a.readerQueue.Peek()
	idx := slices.Index(queue, entry.ID)
	if idx < 0 {
		return
	}
	nextIdx := idx + delta
	if nextIdx < 0 || nextIdx >= len(queue) {
		return
	}
	a.OpenEntry(queue[nextIdx], false)
}

func (a *App) SelectReaderAsset(assetID string) {
	entry := a.readerEntry.Peek()
	if entry == nil {
		return
	}
	asset := findAsset(entry.Assets, assetID)
	if asset == nil {
		return
	}
	a.readerAssetID.Set(asset.ID)
	a.readerHitLine.Set(0)
	a.readerAutoplay.Set(false)
	switch {
	case asset.Kind == "code" && asset.Readable:
		a.readerTab.Set(TabCode)
	case asset.Kind == "text" && asset.Readable:
		a.readerTab.Set(TabDocument)
		a.readerCompare.Set(false)
	default:
		a.readerTab.Set(TabOverview)
		a.readerCompare.Set(false)
	}
}

func (a *App) SelectReaderTab(tab ReaderTab) {
	a.readerCompare.Set(false)
	a.readerTab.Set(tab)
	a.readerHitLine.Set(0)
	entry := a.readerEntry.Peek()
	if entry == nil {
		return
	}
	switch tab {
	case TabOverview:
		cur := findAsset(entry.Assets, a.readerAssetID.Peek())
		if cur == nil || !isMediaKind(cur.Kind) {
			for i := range entry.Assets {
				if isMediaKind(entry.Assets[i].Kind) {
					a.readerAssetID.Set(entry.Assets[i].ID)
					return
				}
			}
			if p := primaryAsset(entry.Assets); p != nil {
				a.readerAssetID.Set(p.ID)
			}
		}
	case TabDocument:
		cur := findAsset(entry.Assets, a.readerAssetID.Peek())
		if cur == nil || cur.Kind != "text" {
			if doc := documentAsset(entry.Assets); doc != nil {
				a.readerAssetID.Set(doc.ID)
			}
		}
	case TabCode:
		cur := findAsset(entry.Assets, a.readerAssetID.Peek())
		if cur == nil || cur.Kind != "code" {
			for i := range entry.Assets {
				if entry.Assets[i].Kind == "code" && entry.Assets[i].Readable {
					a.readerAssetID.Set(entry.Assets[i].ID)
					break
				}
			}
		}
	}
}

func (a *App) PlaybackProgress(assetID string) float64 {
	a.playbackMu.Lock()
	defer a.playbackMu.Unlock()
	return a.playback[assetID]
}

func (a *App) SavePlaybackProgress(assetID string, seconds float64, ended bool) {
	if assetID == "" {
		return
	}
	a.playbackMu.Lock()
	if ended || seconds <= 0.5 {
		delete(a.playback, assetID)
	} else {
		a.playback[assetID] = seconds
	}
	snapshot := make(map[string]float64, len(a.playback))
	for k, v := range a.playback {
		snapshot[k] = v
	}
	a.playbackMu.Unlock()
	_ = a.prefs.Set("playback", snapshot)
}

func (a *App) CopyText(value, label string) {
	if value == "" {
		return
	}
	if err := a.lib.Copy(value); err != nil {
		if a.uiCtx != nil {
			a.uiCtx.WriteClipboard(value)
		} else {
			a.toast("复制失败：" + err.Error())
			return
		}
	}
	a.toast(label + "已复制")
}

func (a *App) CopyEntryID(id string) {
	sid := shortID(id)
	a.CopyText(sid, "内容编码 #"+sid)
}

func (a *App) QuickLookAsset(assetID string) {
	if assetID == "" {
		return
	}
	go func() {
		if err := a.lib.QuickLook(context.Background(), assetID); err != nil {
			postUI(a.uiCtx, func() { a.toast("快速查看失败：" + err.Error()) })
		}
	}()
}

func (a *App) RevealAsset(assetID string) {
	if assetID == "" {
		return
	}
	go func() {
		if err := a.lib.Reveal(context.Background(), assetID); err != nil {
			postUI(a.uiCtx, func() { a.toast("显示文件失败：" + err.Error()) })
		}
	}()
}

func (a *App) ShareAsset(assetID string, title string) {
	if assetID == "" || a.win == nil {
		return
	}
	win := a.win
	go func() {
		if err := a.lib.ShareAsset(context.Background(), win, assetID, mygo.ShareOptions{Title: title}); err != nil {
			postUI(a.uiCtx, func() { a.toast("分享失败：" + err.Error()) })
		}
	}()
}

// AssetDragData 为原生 UI 元素的外部拖放准备只读副本文件数据（支持直接拖入访达或其他应用）。
func (a *App) AssetDragData(asset core.Asset) (transfer.Data, bool) {
	if asset.ID == "" {
		return transfer.Data{}, false
	}
	path := asset.LocalPath
	if copyPath, err := a.rt.ReadOnlyAssetCopy(context.Background(), asset.ID); err == nil && copyPath != "" {
		path = copyPath
	}
	if path == "" {
		return transfer.Data{}, false
	}
	data, err := transfer.FileData(path)
	if err != nil {
		return transfer.Data{}, false
	}
	return data, true
}

func (a *App) ImportPaths(paths []string) {
	if len(paths) == 0 || a.importing.Peek() {
		return
	}
	a.importing.Set(true)
	if a.win != nil {
		a.win.SetProgressBar(mygo.ProgressBar{State: mygo.ProgressIndeterminate})
	}
	go func() {
		entry, err := a.lib.Import(context.Background(), paths)
		postUI(a.uiCtx, func() {
			a.importing.Set(false)
			if a.win != nil {
				a.win.SetProgressBar(mygo.ProgressBar{State: mygo.ProgressNone})
			}
			if err != nil {
				a.toast("收录失败：" + err.Error())
				return
			}
			if entry.ID != "" {
				a.Refresh(false)
				a.OpenEntry(entry.ID, false)
				a.toast("内容已收录到本地库")
			}
		})
	}()
}

func (a *App) ChooseFolderAndImport() {
	if a.win == nil || a.importing.Peek() {
		return
	}
	win := a.win
	a.importing.Set(true)
	win.SetProgressBar(mygo.ProgressBar{State: mygo.ProgressIndeterminate})
	go func() {
		entry, err := a.lib.ChooseAndImportIn(context.Background(), win)
		postUI(a.uiCtx, func() {
			a.importing.Set(false)
			win.SetProgressBar(mygo.ProgressBar{State: mygo.ProgressNone})
			if err != nil {
				a.toast("收录失败：" + err.Error())
				return
			}
			if entry.ID != "" {
				a.Refresh(false)
				a.OpenEntry(entry.ID, false)
				a.toast("文件夹已收录到本地库")
			}
		})
	}()
}

func (a *App) ChooseFilesAndImport() {
	if a.win == nil || a.importing.Peek() {
		return
	}
	win := a.win
	a.importing.Set(true)
	win.SetProgressBar(mygo.ProgressBar{State: mygo.ProgressIndeterminate})
	go func() {
		entry, err := a.lib.ChooseFilesAndImportIn(context.Background(), win)
		postUI(a.uiCtx, func() {
			a.importing.Set(false)
			win.SetProgressBar(mygo.ProgressBar{State: mygo.ProgressNone})
			if err != nil {
				a.toast("收录失败：" + err.Error())
				return
			}
			if entry.ID != "" {
				a.Refresh(false)
				a.OpenEntry(entry.ID, false)
				a.toast("文件已收录到本地库")
			}
		})
	}()
}

func (a *App) SaveEntryPatch(id string, patch core.Patch) error {
	updated, err := a.lib.Update(context.Background(), id, patch)
	if err != nil {
		return err
	}
	if cur := a.readerEntry.Peek(); cur != nil && cur.ID == id {
		cp := updated
		a.readerEntry.Set(&cp)
	}
	a.Refresh(false)
	a.toast("更改已保存")
	return nil
}

func (a *App) RequestDeleteEntry(entry core.Entry) {
	cp := entry
	a.deleteTarget.Set(&cp)
}

func (a *App) ConfirmDeleteEntry() {
	target := a.deleteTarget.Peek()
	if target == nil {
		return
	}
	id := target.ID
	a.deleteTarget.Set(nil)
	if err := a.lib.Delete(context.Background(), id); err != nil {
		a.toast("删除失败：" + err.Error())
		return
	}
	if cur := a.readerEntry.Peek(); cur != nil && cur.ID == id {
		a.CloseReader()
	}
	a.Refresh(false)
	a.toast("条目已删除")
}

func (a *App) FocusSearch() {
	if a.searchField != (ui.Element{}) {
		a.searchField.Focus()
	}
}

func (a *App) OpenCommandPalette() {
	a.palette.Open.Set(true)
}

func (a *App) pageTitle() string {
	if a.query.Get() != "" {
		return "搜索结果"
	}
	switch a.scope.Get() {
	case ScopeRecent:
		return "最近查看"
	case ScopePending:
		return "待提炼"
	}
	sel := a.selectedTags.Get()
	if len(sel) == 1 {
		return a.tagName(sel[0])
	}
	if len(sel) > 1 {
		return fmt.Sprintf("标签筛选 (%d)", len(sel))
	}
	return "全部内容"
}

func hasAllTags(entryTags, required []string) bool {
	for _, want := range required {
		if !slices.Contains(entryTags, want) {
			return false
		}
	}
	return true
}

func hasAssetKind(assets []core.Asset, kind string) bool {
	for _, a := range assets {
		if a.Kind == kind {
			return true
		}
	}
	return false
}

func findAsset(assets []core.Asset, id string) *core.Asset {
	for i := range assets {
		if assets[i].ID == id {
			return &assets[i]
		}
	}
	return nil
}
