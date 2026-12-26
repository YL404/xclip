package uiapp

import (
	"github.com/egoist/mygo/plugins/sfsymbols"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 预解析最小 SVG 回退集合，供非 macOS 环境与无头测试使用；macOS 运行时优先渲染原生 SF Symbols。
func parseIcon(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

var (
	svgGrid      = parseIcon(`<rect x="3" y="3" width="6" height="6" rx="1.2"/><rect x="11" y="3" width="6" height="6" rx="1.2"/><rect x="3" y="11" width="6" height="6" rx="1.2"/><rect x="11" y="11" width="6" height="6" rx="1.2"/>`)
	svgList      = parseIcon(`<path d="M4 5.5h12M4 10h12M4 14.5h12"/>`)
	svgClock     = parseIcon(`<circle cx="10" cy="10" r="7"/><path d="M10 6v4l2.8 1.6"/>`)
	svgDoc       = parseIcon(`<path d="M5.5 2.5h6l3 3v12h-9z"/><path d="M11.5 2.5v3h3"/><path d="M7.5 10h5M7.5 13h3.5"/>`)
	svgCode      = parseIcon(`<path d="M7 6.5L3.5 10 7 13.5M13 6.5L16.5 10 13 13.5M11 4.5l-2 11"/>`)
	svgVideo     = parseIcon(`<rect x="2.5" y="4.5" width="11" height="11" rx="1.8"/><path d="M13.5 8.5l4-2.5v8l-4-2.5"/>`)
	svgImage     = parseIcon(`<rect x="2.5" y="3.5" width="15" height="13" rx="1.8"/><circle cx="7" cy="7.5" r="1.2"/><path d="M3 14l4.2-4.2 3.2 3.2 2.4-2.4L17 14.8"/>`)
	svgAudio     = parseIcon(`<path d="M4 10v2M7 7v8M10 4v12M13 7v8M16 10v2"/>`)
	svgFolder    = parseIcon(`<path d="M2.5 5.5a1.5 1.5 0 0 1 1.5-1.5h4l1.5 2h6.5a1.5 1.5 0 0 1 1.5 1.5v7A1.5 1.5 0 0 1 16 16H4a1.5 1.5 0 0 1-1.5-1.5z"/>`)
	svgPlus      = parseIcon(`<path d="M10 4v12M4 10h12"/>`)
	svgRefresh   = parseIcon(`<path d="M16 10a6 6 0 1 1-1.6-4.1"/><path d="M16 3.5V6h-2.5"/>`)
	svgSun       = parseIcon(`<circle cx="10" cy="10" r="3.5"/><path d="M10 2.5v2M10 15.5v2M2.5 10h2M15.5 10h2M4.7 4.7l1.4 1.4M13.9 13.9l1.4 1.4M15.3 4.7l-1.4 1.4M6.1 13.9l-1.4 1.4"/>`)
	svgMoon      = parseIcon(`<path d="M15.5 11.8A6 6 0 0 1 8.2 4.5a6.2 6.2 0 1 0 7.3 7.3z"/>`)
	svgAuto      = parseIcon(`<circle cx="10" cy="10" r="6.5"/><path d="M10 3.5v13"/>`)
	svgSidebar   = parseIcon(`<rect x="2.5" y="3.5" width="15" height="13" rx="2"/><path d="M7.5 3.5v13"/>`)
	svgInspector = parseIcon(`<rect x="2.5" y="3.5" width="15" height="13" rx="2"/><path d="M12.5 3.5v13"/>`)
	svgLayers    = parseIcon(`<path d="M10 3.5L3 7l7 3.5L17 7z"/><path d="M3 10.5L10 14l7-3.5"/><path d="M3 14l7 3.5L17 14"/>`)
	svgEye       = parseIcon(`<path d="M2.5 10s3-5 7.5-5 7.5 5 7.5 5-3 5-7.5 5-7.5-5-7.5-5z"/><circle cx="10" cy="10" r="2.2"/>`)
	svgShare     = parseIcon(`<path d="M10 12.5V3.5M6.5 6.8L10 3.3l3.5 3.5"/><path d="M4.5 10.5v5a1.5 1.5 0 0 0 1.5 1.5h8a1.5 1.5 0 0 0 1.5-1.5v-5"/>`)
	svgCopy      = parseIcon(`<rect x="7" y="7" width="9" height="9" rx="1.5"/><path d="M13 7V5.5A1.5 1.5 0 0 0 11.5 4h-6A1.5 1.5 0 0 0 4 5.5v6A1.5 1.5 0 0 0 5.5 13H7"/>`)
	svgCheck     = parseIcon(`<path d="M4.5 10.5l3.5 3.5 7.5-8"/>`)
	svgEdit      = parseIcon(`<path d="M13.5 3.5l3 3-8.5 8.5H5v-3z"/>`)
	svgTrash     = parseIcon(`<path d="M4 6h12M7.5 6V4h5v2M6 6l.8 10h6.4L14 6"/>`)
	svgClose     = parseIcon(`<path d="M5 5l10 10M15 5L5 15"/>`)
	svgLeft      = parseIcon(`<path d="M12.5 4.5L7 10l5.5 5.5"/>`)
	svgRight     = parseIcon(`<path d="M7.5 4.5L13 10l-5.5 5.5"/>`)
	svgExpand    = parseIcon(`<path d="M12.5 3.5h4v4M7.5 16.5h-4v-4M16.5 3.5L11.5 8.5M3.5 16.5l5-5"/>`)
	svgCompare   = parseIcon(`<rect x="2.5" y="4" width="15" height="12" rx="1.8"/><path d="M10 4v12"/>`)
	svgPlay      = parseIcon(`<path d="M6.5 4.5l9 5.5-9 5.5z" fill="currentColor" stroke="none"/>`)
	svgPause     = parseIcon(`<rect x="5.5" y="4.5" width="3" height="11" rx="0.8" fill="currentColor" stroke="none"/><rect x="11.5" y="4.5" width="3" height="11" rx="0.8" fill="currentColor" stroke="none"/>`)
	svgSpeaker   = parseIcon(`<path d="M3.5 8h3l4-3.5v11L6.5 12h-3z"/><path d="M13.5 7.5a3.5 3.5 0 0 1 0 5M15.5 5.5a6.5 6.5 0 0 1 0 9"/>`)
	svgMuted     = parseIcon(`<path d="M3.5 8h3l4-3.5v11L6.5 12h-3z"/><path d="M13.5 8l4 4M17.5 8l-4 4"/>`)
	svgPiP       = parseIcon(`<rect x="2.5" y="4" width="15" height="12" rx="1.8"/><rect x="10" y="9.5" width="5.5" height="4.5" rx="1"/>`)
	svgCommand   = parseIcon(`<path d="M7.5 7.5h5v5h-5zM7.5 7.5A2 2 0 1 1 5.5 5.5h2zM12.5 7.5A2 2 0 1 0 14.5 5.5h-2zM7.5 12.5A2 2 0 1 0 5.5 14.5h2zM12.5 12.5A2 2 0 1 1 14.5 14.5h-2z"/>`)
	svgInfo      = parseIcon(`<circle cx="10" cy="10" r="7"/><path d="M10 9v4.5M10 6.5h.01"/>`)
	svgSearch    = parseIcon(`<circle cx="9" cy="9" r="5.5"/><path d="M13.2 13.2L17 17"/>`)
	svgTag       = parseIcon(`<path d="M3.5 10.2V4.5a1 1 0 0 1 1-1h5.7l6.3 6.3a1.4 1.4 0 0 1 0 2l-4.7 4.7a1.4 1.4 0 0 1-2 0z"/><circle cx="7" cy="7" r="1"/>`)
	svgChevronD  = parseIcon(`<path d="M5.5 7.5L10 12l4.5-4.5"/>`)
)

// symbolIcon 优先在 macOS 上使用原生 SF Symbols，在其他环境或测试中回退到统一线框 SVG。
func symbolIcon(sfName string, fallback *ui.SVG, size float32, color s.Color) ui.Element {
	if sfsymbols.Available() && sfName != "" {
		sym := sfsymbols.Symbol(sfName).Size(size).Weight(sfsymbols.Medium)
		if color != (s.Color{}) {
			sym = sym.Color(color)
		}
		if fallback != nil {
			sym = sym.Fallback(fallback)
		}
		return sym.Element
	}
	st := s.Of(s.Width(size), s.Height(size), s.NoShrink(true))
	if color != (s.Color{}) {
		st = s.Of(st, s.TextColor(color))
	}
	return ui.Icon(fallback).Style(st)
}

func assetSymbolName(kind string) (string, *ui.SVG) {
	switch kind {
	case "video":
		return "film", svgVideo
	case "image":
		return "photo", svgImage
	case "code":
		return "chevron.left.forwardslash.chevron.right", svgCode
	case "audio":
		return "waveform", svgAudio
	case "text":
		return "doc.text", svgDoc
	default:
		return "doc", svgDoc
	}
}
