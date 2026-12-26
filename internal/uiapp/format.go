package uiapp

import (
	"fmt"
	"math"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/YL404/xclip/internal/core"
)

func shortID(id string) string {
	return core.ShortID(id)
}

func startOfDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

func dayDistance(t time.Time) int {
	if t.IsZero() {
		return 1 << 20
	}
	now := startOfDay(time.Now())
	then := startOfDay(t.In(time.Local))
	return int(math.Round(now.Sub(then).Hours() / 24))
}

func relativeDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	local := t.In(time.Local)
	days := dayDistance(local)
	switch {
	case days <= 0:
		return "今天"
	case days == 1:
		return "昨天"
	case days < 7:
		return fmt.Sprintf("%d 天前", days)
	case local.Year() == time.Now().Year():
		return fmt.Sprintf("%d月%d日", local.Month(), local.Day())
	default:
		return fmt.Sprintf("%d年%d月", local.Year(), local.Month())
	}
}

func shortDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	local := t.In(time.Local)
	if local.Year() == time.Now().Year() {
		return fmt.Sprintf("%d月%d日", local.Month(), local.Day())
	}
	return fmt.Sprintf("%d年%d月%d日", local.Year(), local.Month(), local.Day())
}

func formatDuration(seconds float64) string {
	if seconds <= 0 || math.IsNaN(seconds) || math.IsInf(seconds, 0) {
		return ""
	}
	total := int(math.Floor(seconds))
	m := total / 60
	sec := total % 60
	return fmt.Sprintf("%d:%02d", m, sec)
}

func formatBytes(bytes int64) string {
	switch {
	case bytes < 1024:
		return fmt.Sprintf("%d B", bytes)
	case bytes < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	case bytes < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
	default:
		return fmt.Sprintf("%.1f GB", float64(bytes)/(1024*1024*1024))
	}
}

func kindLabel(kind string) string {
	switch kind {
	case "text":
		return "文档"
	case "code":
		return "代码"
	case "image":
		return "图片"
	case "video":
		return "视频"
	case "audio":
		return "音频"
	case "file":
		return "文件"
	default:
		return kind
	}
}

func pathParts(p string) (name, dir string) {
	idx := strings.LastIndex(p, "/")
	if idx < 0 {
		return p, ""
	}
	return p[idx+1:], p[:idx]
}

func sourceLabel(raw string) string {
	if raw == "" {
		return "本地收录"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "本地收录"
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if host == "x.com" || strings.HasSuffix(host, ".x.com") || host == "twitter.com" || strings.HasSuffix(host, ".twitter.com") {
		return "来自 X"
	}
	return host
}

func uniqueContentBytes(entries []core.SearchResult) int64 {
	seen := make(map[string]struct{}, len(entries))
	var total int64
	for _, entry := range entries {
		for _, asset := range entry.Assets {
			if _, ok := seen[asset.SHA256]; !ok {
				seen[asset.SHA256] = struct{}{}
				total += asset.Size
			}
		}
	}
	return total
}

func documentAsset(assets []core.Asset) *core.Asset {
	for i := range assets {
		lower := strings.ToLower(assets[i].Path)
		if lower == "readme.md" || strings.HasSuffix(lower, "/readme.md") {
			return &assets[i]
		}
	}
	for i := range assets {
		if assets[i].Kind == "text" && assets[i].Readable {
			return &assets[i]
		}
	}
	return nil
}

func primaryAsset(assets []core.Asset) *core.Asset {
	for i := range assets {
		if assets[i].Kind == "video" {
			return &assets[i]
		}
	}
	for i := range assets {
		if assets[i].Kind == "image" {
			return &assets[i]
		}
	}
	if doc := documentAsset(assets); doc != nil {
		return doc
	}
	for i := range assets {
		if assets[i].Kind == "code" {
			return &assets[i]
		}
	}
	if len(assets) > 0 {
		return &assets[0]
	}
	return nil
}

func firstMatch(entry core.SearchResult) *core.Match {
	for i := range entry.Matches {
		if entry.Matches[i].AssetID != "" {
			return &entry.Matches[i]
		}
	}
	if len(entry.Matches) > 0 {
		return &entry.Matches[0]
	}
	return nil
}

func resolveEntryAsset(raw, basePath string, assets []core.Asset) *core.Asset {
	if raw == "" || strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "#") {
		return nil
	}
	if idx := strings.IndexByte(raw, ':'); idx > 0 {
		scheme := raw[:idx]
		if !strings.ContainsAny(scheme, "/\\.") {
			return nil
		}
	}
	cleanRaw := raw
	if i := strings.IndexAny(cleanRaw, "?#"); i >= 0 {
		cleanRaw = cleanRaw[:i]
	}
	decoded, err := url.PathUnescape(cleanRaw)
	if err != nil {
		return nil
	}
	baseDir := path.Dir(basePath)
	if baseDir == "." {
		baseDir = ""
	}
	joined := path.Clean(path.Join(baseDir, decoded))
	if joined == "." || strings.HasPrefix(joined, "../") || joined == ".." {
		return nil
	}
	for i := range assets {
		if assets[i].Path == joined {
			return &assets[i]
		}
	}
	return nil
}

var (
	reCodeFence   = regexp.MustCompile("(?s)```.*?```")
	reHTMLTag     = regexp.MustCompile(`<[^>]*>`)
	reMDLink      = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	reMetaPrefix  = regexp.MustCompile(`^(#|[-*]|\d+\.|来源|作者|环境|标签|文件结构|\|)`)
	reMultiSpaces = regexp.MustCompile(`\s+`)
)

func contentExcerpt(text string) string {
	cleaned := reCodeFence.ReplaceAllString(text, "")
	cleaned = reHTMLTag.ReplaceAllString(cleaned, "")
	rawParas := regexp.MustCompile(`\n\s*\n`).Split(cleaned, -1)
	var chosen string
	var first string
	for _, p := range rawParas {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" || reMetaPrefix.MatchString(trimmed) {
			continue
		}
		if first == "" {
			first = trimmed
		}
		if len([]rune(trimmed)) >= 20 {
			chosen = trimmed
			break
		}
	}
	if chosen == "" {
		chosen = first
	}
	chosen = reMDLink.ReplaceAllString(chosen, "$1")
	chosen = strings.NewReplacer("*", "", "`", "", "_", "").Replace(chosen)
	chosen = strings.TrimSpace(reMultiSpaces.ReplaceAllString(chosen, " "))
	runes := []rune(chosen)
	if len(runes) > 180 {
		return string(runes[:180]) + "…"
	}
	return chosen
}

// stripLeadingH1 移除 Markdown 开头与标题重复的一级标题行。
func stripLeadingH1(text string) string {
	trimmed := strings.TrimLeft(text, "\r\n")
	if strings.HasPrefix(trimmed, "# ") {
		if idx := strings.IndexByte(trimmed, '\n'); idx >= 0 {
			return strings.TrimLeft(trimmed[idx+1:], "\r\n")
		}
		return ""
	}
	return text
}

// bundleBadgeText 为包含多个附件的条目生成紧凑组合标识（纯多图已有右下角张数，不重复展示）。
func bundleBadgeText(assets []core.Asset) string {
	if len(assets) <= 1 {
		return ""
	}
	allImages := true
	hasCode := false
	hasVideo := false
	hasDoc := false
	for _, item := range assets {
		if item.Kind != "image" {
			allImages = false
		}
		switch item.Kind {
		case "code":
			hasCode = true
		case "video":
			hasVideo = true
		case "text":
			hasDoc = true
		}
	}
	if allImages {
		return ""
	}
	p := primaryAsset(assets)
	if hasCode && (p == nil || p.Kind != "code") {
		return fmt.Sprintf("%d 文件 · 含代码", len(assets))
	}
	if hasVideo && (p == nil || p.Kind != "video") {
		return fmt.Sprintf("%d 文件 · 含视频", len(assets))
	}
	if hasDoc && (p == nil || p.Kind != "text") {
		return fmt.Sprintf("%d 文件 · 含文档", len(assets))
	}
	return fmt.Sprintf("%d 文件", len(assets))
}

type highlightSegment struct {
	text  string
	match bool
}

// splitHighlightSegments 按空白拆分检索词并在片段中标记所有大小写不敏感命中区间。
func splitHighlightSegments(text, query string) []highlightSegment {
	if text == "" {
		return nil
	}
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(terms) == 0 {
		return []highlightSegment{{text: text}}
	}

	lower := strings.ToLower(text)
	// 若小写化导致字节长度与原文不一致，安全退回整段文本避免切分越界。
	if len(lower) != len(text) {
		return []highlightSegment{{text: text}}
	}

	marks := make([]bool, len(text))
	for _, term := range terms {
		if term == "" {
			continue
		}
		start := 0
		for start < len(lower) {
			idx := strings.Index(lower[start:], term)
			if idx < 0 {
				break
			}
			from := start + idx
			to := from + len(term)
			for i := from; i < to && i < len(marks); i++ {
				marks[i] = true
			}
			start = to
		}
	}

	segs := make([]highlightSegment, 0, 8)
	curStart := 0
	curMatch := marks[0]
	for i := 1; i < len(text); i++ {
		if marks[i] != curMatch {
			segs = append(segs, highlightSegment{text: text[curStart:i], match: curMatch})
			curStart = i
			curMatch = marks[i]
		}
	}
	segs = append(segs, highlightSegment{text: text[curStart:], match: curMatch})
	return segs
}
