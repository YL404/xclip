package uiapp

import (
	"context"
	"os"
	"strings"
	"sync"

	"github.com/YL404/xclip/internal/core"
	"github.com/YL404/xclip/internal/service"
	"github.com/egoist/mygo/ui"
)

// MediaPreview 表示视频缩略图与时长缓存项。
type MediaPreview struct {
	Poster   ui.ImageSource
	Duration float64
	Loaded   bool
}

// MediaCache 管理图片缩略图、视频封面帧与文本正文的异步加载和内存缓存。
type MediaCache struct {
	rt *service.Runtime

	mu        sync.Mutex
	images    map[string]*ui.Signal[ui.ImageSource]
	imgLoaded map[string]bool
	videos    map[string]*ui.Signal[MediaPreview]
	vidLoaded map[string]bool
	texts     map[string]*ui.Signal[string]
	txtLoaded map[string]bool
	sem       chan struct{}
}

func NewMediaCache(rt *service.Runtime) *MediaCache {
	return &MediaCache{
		rt:        rt,
		images:    make(map[string]*ui.Signal[ui.ImageSource]),
		imgLoaded: make(map[string]bool),
		videos:    make(map[string]*ui.Signal[MediaPreview]),
		vidLoaded: make(map[string]bool),
		texts:     make(map[string]*ui.Signal[string]),
		txtLoaded: make(map[string]bool),
		sem:       make(chan struct{}, 3),
	}
}

func (m *MediaCache) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	clear(m.images)
	clear(m.imgLoaded)
	clear(m.videos)
	clear(m.vidLoaded)
	clear(m.texts)
	clear(m.txtLoaded)
}

// Image 返回指定附件按最大边长缩放后的异步图像信号。
func (m *MediaCache) Image(asset core.Asset, maxSide int, uiCtx *ui.Context) *ui.Signal[ui.ImageSource] {
	key := asset.ID
	if maxSide > 0 {
		key = asset.ID + "@" + itoa(maxSide)
	}
	m.mu.Lock()
	sig, ok := m.images[key]
	if !ok {
		sig = ui.NewSignal[ui.ImageSource](nil)
		m.images[key] = sig
	}
	already := m.imgLoaded[key]
	if !already {
		m.imgLoaded[key] = true
	}
	m.mu.Unlock()

	if !already && asset.LocalPath != "" {
		go func() {
			m.sem <- struct{}{}
			defer func() { <-m.sem }()
			src := decodeLocalImage(asset.LocalPath, maxSide)
			if src == nil {
				return
			}
			postUI(uiCtx, func() { sig.Set(src) })
		}()
	}
	return sig
}

// VideoPreview 返回指定视频附件的异步封面帧与时长信号。
func (m *MediaCache) VideoPreview(asset core.Asset, uiCtx *ui.Context) *ui.Signal[MediaPreview] {
	m.mu.Lock()
	sig, ok := m.videos[asset.ID]
	if !ok {
		sig = ui.NewSignal(MediaPreview{})
		m.videos[asset.ID] = sig
	}
	already := m.vidLoaded[asset.ID]
	if !already {
		m.vidLoaded[asset.ID] = true
	}
	m.mu.Unlock()

	if !already && m.rt != nil {
		go func() {
			m.sem <- struct{}{}
			defer func() { <-m.sem }()
			posterPath, dur, err := m.rt.VideoPreviewAsset(context.Background(), asset.ID)
			var src ui.ImageSource
			if err == nil && posterPath != "" {
				src = decodeLocalImage(posterPath, 640)
			}
			res := MediaPreview{Poster: src, Duration: dur, Loaded: true}
			postUI(uiCtx, func() { sig.Set(res) })
		}()
	}
	return sig
}

// Text 返回指定文本或代码附件的正文信号；本地 SQLite 文本读取极快，创建信号时直接携带初始值以便首帧完整渲染。
func (m *MediaCache) Text(entryID string, asset core.Asset, _ *ui.Context) *ui.Signal[string] {
	m.mu.Lock()
	if sig, ok := m.texts[asset.ID]; ok && m.txtLoaded[asset.ID] {
		m.mu.Unlock()
		return sig
	}
	m.mu.Unlock()

	var content string
	if m.rt != nil {
		if loaded, err := m.rt.Library().Text(context.Background(), entryID, asset.Path); err == nil {
			content = loaded
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if sig, ok := m.texts[asset.ID]; ok {
		return sig
	}
	sig := ui.NewSignal(content)
	m.texts[asset.ID] = sig
	m.txtLoaded[asset.ID] = true
	return sig
}

// PreloadImageSync 供视觉快照与测试同步解码单张图片，确保首帧即包含真实封面。
func (m *MediaCache) PreloadImageSync(asset core.Asset, maxSide int) {
	if asset.LocalPath == "" {
		return
	}
	key := asset.ID
	if maxSide > 0 {
		key = asset.ID + "@" + itoa(maxSide)
	}
	src := decodeLocalImage(asset.LocalPath, maxSide)
	if src == nil {
		return
	}
	m.mu.Lock()
	sig, ok := m.images[key]
	if !ok {
		sig = ui.NewSignal[ui.ImageSource](src)
		m.images[key] = sig
	} else {
		sig.Set(src)
	}
	m.imgLoaded[key] = true
	m.mu.Unlock()
}

// LoadSyncImage 供 ui/markdown.Options.LoadImage（已在后台协程执行）同步加载库内图片。
func (m *MediaCache) LoadSyncImage(entry core.Entry, basePath, rawURL string) (ui.ImageSource, error) {
	asset := resolveEntryAsset(rawURL, basePath, entry.Assets)
	if asset == nil || asset.Kind != "image" || asset.LocalPath == "" {
		return nil, os.ErrNotExist
	}
	data, err := os.ReadFile(asset.LocalPath)
	if err != nil {
		return nil, err
	}
	// 禁止 SVG 当图片在渲染器中执行，仅加载安全光栅图。
	if strings.HasSuffix(strings.ToLower(asset.Path), ".svg") {
		return nil, os.ErrInvalid
	}
	return ui.DecodeBitmapScaled(data, 1600)
}

func decodeLocalImage(filePath string, maxSide int) ui.ImageSource {
	data, err := os.ReadFile(filePath)
	if err != nil || len(data) == 0 {
		return nil
	}
	if maxSide > 0 {
		bmp, err := ui.DecodeBitmapScaled(data, maxSide)
		if err == nil {
			return bmp
		}
	}
	bmp, err := ui.DecodeBitmap(data)
	if err != nil {
		return nil
	}
	return bmp
}

func postUI(uiCtx *ui.Context, fn func()) {
	if uiCtx != nil {
		uiCtx.Post(fn)
		return
	}
	fn()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
