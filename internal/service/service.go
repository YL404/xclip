package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/YL404/xclip/internal/core"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

var LibraryChanged = mygo.NewEvent[struct{}]("library:changed")

// Runtime 管理内容库连接与后台监听生命周期。
type Runtime struct {
	mu        sync.Mutex
	root      string
	db        *core.Store
	nextSub   int
	listeners map[int]func()
}

func NewRuntime(root string) *Runtime {
	return &Runtime{root: root}
}

// Subscribe 注册内容库变更监听（供原生 UI 进程内订阅，返回取消订阅函数）。
func (r *Runtime) Subscribe(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	r.mu.Lock()
	if r.listeners == nil {
		r.listeners = make(map[int]func())
	}
	id := r.nextSub
	r.nextSub++
	r.listeners[id] = fn
	r.mu.Unlock()
	return func() {
		r.mu.Lock()
		delete(r.listeners, id)
		r.mu.Unlock()
	}
}

func (r *Runtime) notify() {
	LibraryChanged.Broadcast(struct{}{})
	r.mu.Lock()
	fns := make([]func(), 0, len(r.listeners))
	for _, fn := range r.listeners {
		fns = append(fns, fn)
	}
	r.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

// Library 返回仅包含前端所需 RPC 方法的服务句柄。
func (r *Runtime) Library() *Library {
	return &Library{runtime: r}
}

// Watch 监听内容库数据库文件变动，发现其他进程提交后立即广播 library:changed；
// 若当前环境无法启用系统文件监听，则自动回退到 2 秒轮询。
func (r *Runtime) Watch(ctx context.Context) {
	var last int64
	if store, err := r.store(ctx); err == nil {
		if version, err := store.DataVersion(ctx); err == nil {
			last = version
		}
	}
	if mygo.App.IsReady() {
		watcher, err := mygo.WatchFiles(ctx, r.root, mygo.FileWatchOptions{
			Debounce:     80 * time.Millisecond,
			PollInterval: 2 * time.Second,
			Ignore: func(rel string, isDir bool) bool {
				return isDir || !isLibraryDBFile(rel)
			},
		})
		if err == nil {
			defer watcher.Close()
			for {
				if _, err := watcher.Next(ctx); err != nil {
					if ctx.Err() != nil {
						return
					}
					break
				}
				r.checkDataVersion(ctx, &last)
			}
		}
	}
	r.pollWatch(ctx, &last)
}

func isLibraryDBFile(rel string) bool {
	return rel == "library.db" || strings.HasPrefix(rel, "library.db-")
}

func (r *Runtime) checkDataVersion(ctx context.Context, last *int64) bool {
	store, err := r.store(ctx)
	if err != nil {
		return false
	}
	version, err := store.DataVersion(ctx)
	if err != nil {
		return false
	}
	changed := *last != 0 && version != *last
	*last = version
	if changed {
		r.notify()
	}
	return changed
}

func (r *Runtime) pollWatch(ctx context.Context, last *int64) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		r.checkDataVersion(ctx, last)
	}
}

func (r *Runtime) open(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.db != nil {
		return nil
	}
	store, err := core.Open(ctx, r.root)
	if err != nil {
		return err
	}
	r.db = store
	return nil
}

func (r *Runtime) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.db == nil {
		return
	}
	_ = r.db.Close()
	r.db = nil
}

func (r *Runtime) store(ctx context.Context) (*core.Store, error) {
	if err := r.open(ctx); err != nil {
		return nil, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.db, nil
}

func (r *Runtime) serve(ctx context.Context, id string) (string, string, error) {
	store, err := r.store(ctx)
	if err != nil {
		return "", "", err
	}
	path, name, err := store.AssetPath(ctx, id)
	if err != nil {
		return "", "", err
	}
	if _, err := os.Stat(path); err != nil {
		return "", "", err
	}
	return path, name, nil
}

// Library 是绑定到 MyGo 前端的前端 RPC 服务。
type Library struct {
	runtime *Runtime
}

func (l *Library) Search(ctx context.Context, query string, tags []string, kind string) ([]core.SearchResult, error) {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return nil, err
	}
	return store.Search(ctx, core.SearchOptions{Query: query, Tags: tags, Kind: kind, AllResults: true})
}

func (l *Library) Get(ctx context.Context, id string) (core.Entry, error) {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return core.Entry{}, err
	}
	return store.Get(ctx, id)
}

func (l *Library) Text(ctx context.Context, id, path string) (string, error) {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return "", err
	}
	return store.AssetText(ctx, id, path)
}

func (l *Library) Tags(ctx context.Context) ([]core.Tag, error) {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return nil, err
	}
	return store.Tags(ctx)
}

func (l *Library) Update(ctx context.Context, id string, patch core.Patch) (core.Entry, error) {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return core.Entry{}, err
	}
	entry, err := store.Patch(ctx, id, patch)
	if err == nil {
		l.runtime.notify()
	}
	return entry, err
}

func (l *Library) Delete(ctx context.Context, id string) error {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return err
	}
	if err := store.Delete(ctx, id); err != nil {
		return err
	}
	l.runtime.notify()
	return nil
}

func (l *Library) Import(ctx context.Context, paths []string) (core.Entry, error) {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return core.Entry{}, err
	}
	entry, err := store.Import(ctx, core.Import{Paths: paths})
	if err == nil {
		l.runtime.notify()
	}
	return entry, err
}

func (l *Library) chooseAndImport(ctx context.Context, opts mygo.OpenDialogOptions) (core.Entry, error) {
	window := mygo.CallerWindow(ctx)
	if window == nil {
		return core.Entry{}, errors.New("无法取得当前窗口")
	}
	opts.Parent = window
	paths, err := mygo.Dialog.Open(opts)
	if err != nil || len(paths) == 0 {
		return core.Entry{}, err
	}
	return l.Import(ctx, paths)
}

func (l *Library) ChooseAndImport(ctx context.Context) (core.Entry, error) {
	return l.chooseAndImport(ctx, mygo.OpenDialogOptions{Directory: true, Title: "选择要收录的文件夹"})
}

func (l *Library) ChooseFilesAndImport(ctx context.Context) (core.Entry, error) {
	return l.chooseAndImport(ctx, mygo.OpenDialogOptions{Multiple: true, Title: "选择要收录的文件"})
}

func (l *Library) Copy(text string) error {
	return mygo.Clipboard.Write(transfer.TextData(text))
}

func (l *Library) Reveal(ctx context.Context, assetID string) error {
	store, err := l.runtime.store(ctx)
	if err != nil {
		return err
	}
	path, _, err := store.AssetPath(ctx, assetID)
	if err != nil {
		return err
	}
	mygo.Shell.ShowItemInFolder(path)
	return nil
}

// QuickLook 使用 macOS 快速查看面板预览库内原件的只读副本。
func (l *Library) QuickLook(ctx context.Context, assetID string) error {
	path, err := l.runtime.ReadOnlyAssetCopy(ctx, assetID)
	if err != nil {
		return err
	}
	return mygo.Shell.PreviewItem(path)
}

// ShareAsset 使用系统分享面板分享附件的带扩展名只读副本。
func (l *Library) ShareAsset(ctx context.Context, win *mygo.Window, assetID string, opts mygo.ShareOptions) error {
	if win == nil {
		return errors.New("无法取得当前窗口")
	}
	path, err := l.runtime.ReadOnlyAssetCopy(ctx, assetID)
	if err != nil {
		return err
	}
	opts.Files = []string{path}
	return win.Share(opts)
}

// ReadOnlyAssetCopy 返回库内原件带原始文件名的只读缓存副本，供系统预览、音视频解码、分享与拖出使用。
func (r *Runtime) ReadOnlyAssetCopy(ctx context.Context, assetID string) (string, error) {
	return r.quickLookPath(ctx, assetID)
}

// ChooseAndImportIn 使用指定窗口作为父窗口选择文件夹并收录。
func (l *Library) ChooseAndImportIn(ctx context.Context, win *mygo.Window) (core.Entry, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    win,
		Directory: true,
		Title:     "选择要收录的文件夹",
	})
	if err != nil || len(paths) == 0 {
		return core.Entry{}, err
	}
	return l.Import(ctx, paths)
}

// ChooseFilesAndImportIn 使用指定窗口作为父窗口选择多个文件并收录。
func (l *Library) ChooseFilesAndImportIn(ctx context.Context, win *mygo.Window) (core.Entry, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:   win,
		Multiple: true,
		Title:    "选择要收录的文件",
	})
	if err != nil || len(paths) == 0 {
		return core.Entry{}, err
	}
	return l.Import(ctx, paths)
}

// SetTheme 同步原生窗口与系统弹窗的深浅外观。
func (l *Library) SetTheme(mode string) error {
	switch mode {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	case "", "system":
		mygo.Theme.SetSource(mygo.ThemeSystem)
	default:
		return fmt.Errorf("不支持的主题模式: %s", mode)
	}
	return nil
}
