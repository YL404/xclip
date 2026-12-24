package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	maxFetchBytes  = 20 << 20
	fetchUserAgent = "xclip/0.2 (+local content library)"
)

var (
	fetchHTTPClient   = &http.Client{Timeout: 45 * time.Second}
	fxTwitterEndpoint = func(ref xRef) string {
		return "https://api.fxtwitter.com/2/status/" + ref.ID
	}
)

type fetchedRemote struct {
	Title         string
	Kind          string
	Text          string
	Source        string
	Media         []RemoteMedia
	SelectedMedia []int
	renderText    func(selected map[int]bool) string
}

type fetcher struct {
	client *http.Client
}

func newFetcher() *fetcher {
	return &fetcher{client: fetchHTTPClient}
}

// InspectURL 读取远程链接的结构化正文与媒体清单，不写入内容库。
func InspectURL(ctx context.Context, rawURL string) (InspectedURL, error) {
	canonical, err := canonicalURL(rawURL)
	if err != nil {
		return InspectedURL{}, err
	}
	remote, err := newFetcher().fetch(ctx, canonical)
	if err != nil {
		return InspectedURL{}, err
	}
	text := remote.Text
	if remote.renderText != nil {
		text = remote.renderText(nil)
	}
	media := remote.Media
	if media == nil {
		media = []RemoteMedia{}
	}
	return InspectedURL{
		Title:         remote.Title,
		Source:        remote.Source,
		Kind:          remote.Kind,
		Text:          text,
		Media:         media,
		SelectedMedia: remote.SelectedMedia,
	}, nil
}

// ImportURL 抓取并收录链接。常规整帖抓取失败时仍保留来源链接，避免 agent 流程丢失意图；
// 显式指定媒体序号或仅收媒体时则直接报错。
func (s *Store) ImportURL(ctx context.Context, rawURL string, opts ImportURLOptions) (Entry, error) {
	canonical, err := canonicalURL(rawURL)
	if err != nil {
		return Entry{}, err
	}
	if opts.Summary != "" {
		opts.Summary, err = ValidateSummary(opts.Summary)
		if err != nil {
			return Entry{}, err
		}
	}
	if opts.Source != "" {
		opts.Source, err = canonicalURL(opts.Source)
		if err != nil {
			return Entry{}, fmt.Errorf("无效来源链接: %w", err)
		}
	}
	remote, fetchErr := newFetcher().fetch(ctx, canonical)
	if fetchErr != nil {
		if opts.MediaOnly || len(opts.MediaIndices) > 0 {
			return Entry{}, fetchErr
		}
		source := canonical
		if opts.Source != "" {
			source = opts.Source
		}
		title := opts.Title
		if title == "" {
			title = source
		}
		return s.Import(ctx, Import{
			Title: title, Summary: opts.Summary, Note: opts.Note, Source: source,
			Text: source + "\n" + describeFetchFailure(fetchErr), TextName: "source-url.txt", Tags: opts.Tags,
		})
	}
	if remote.Source == "" {
		remote.Source = canonical
	}
	if opts.Source != "" {
		remote.Source = opts.Source
	}
	title := opts.Title
	if title == "" {
		title = remote.Title
	}
	if title == "" {
		title = remote.Source
	}
	selected, explicitSelection, err := selectMedia(remote.Media, opts.MediaIndices, remote.SelectedMedia)
	if err != nil {
		return Entry{}, err
	}
	if opts.MediaOnly && len(selected) == 0 {
		return Entry{}, errors.New("该链接没有可保存的媒体附件")
	}
	text := remote.Text
	if remote.renderText != nil {
		selectedSet := make(map[int]bool, len(selected))
		for _, item := range selected {
			selectedSet[item.Index] = true
		}
		text = remote.renderText(selectedSet)
	}
	if opts.MediaOnly {
		text = ""
	}
	if text != "" || len(selected) > 0 {
		return s.importFetched(ctx, remote.Source, title, text, selected, explicitSelection || opts.MediaOnly, opts)
	}
	return s.Import(ctx, Import{
		Title: title, Summary: opts.Summary, Note: opts.Note, Source: remote.Source,
		Text: remote.Source + "\n" + describeFetchFailure(nil), TextName: "source-url.txt", Tags: opts.Tags,
	})
}

func selectMedia(all []RemoteMedia, explicit []int, implicit []int) ([]RemoteMedia, bool, error) {
	chosen := explicit
	isTargeted := len(explicit) > 0
	if len(chosen) == 0 && len(implicit) > 0 {
		chosen = implicit
		isTargeted = true
	}
	if len(chosen) == 0 {
		return all, false, nil
	}
	byIndex := make(map[int]RemoteMedia, len(all))
	for _, item := range all {
		byIndex[item.Index] = item
	}
	seen := make(map[int]bool, len(chosen))
	result := make([]RemoteMedia, 0, len(chosen))
	for _, idx := range chosen {
		if idx < 1 || idx > len(all) {
			return nil, true, fmt.Errorf("媒体序号 %d 超出范围（共 %d 个媒体）", idx, len(all))
		}
		if seen[idx] {
			continue
		}
		seen[idx] = true
		item, ok := byIndex[idx]
		if !ok {
			return nil, true, fmt.Errorf("找不到媒体序号 %d", idx)
		}
		result = append(result, item)
	}
	return result, isTargeted, nil
}

func describeFetchFailure(err error) string {
	if err == nil {
		return "页面没有返回可提取的正文。"
	}
	return "抓取失败，已保留来源链接：" + err.Error()
}

func (s *Store) importFetched(ctx context.Context, source, title, text string, media []RemoteMedia, strictMedia bool, opts ImportURLOptions) (Entry, error) {
	var files []sourceFile
	tempDir, err := os.MkdirTemp("", "xclip-fetch-")
	if err != nil {
		return Entry{}, err
	}
	defer func() { _ = os.RemoveAll(tempDir) }()

	usedNames := map[string]bool{}
	if text != "" {
		textPath := filepath.Join(tempDir, "content.md")
		if err := os.WriteFile(textPath, []byte(text), 0o600); err != nil {
			return Entry{}, err
		}
		files = append(files, sourceFile{path: textPath, relative: "content.md"})
		usedNames["content.md"] = true
	}

	dl := newFetcher()
	for i, asset := range media {
		name := strings.TrimSpace(asset.Name)
		if name == "" {
			name = fmt.Sprintf("media-%d", i+1)
		}
		name = filepath.Base(name)
		if ext := extensionFor(asset.ContentType, asset.URL); ext != "" && filepath.Ext(name) == "" {
			name += ext
		}
		rawTarget := filepath.Join(tempDir, fmt.Sprintf("download-%d", i+1))
		contentType, err := dl.download(ctx, asset.URL, rawTarget)
		if err != nil {
			if strictMedia {
				return Entry{}, fmt.Errorf("下载媒体 %s 失败: %w", name, err)
			}
			// 常规网页或整帖抓取时，单个媒体失败不丢正文。
			continue
		}
		if filepath.Ext(name) == "" {
			if ext := extensionFor(contentType, asset.URL); ext != "" {
				name += ext
			}
		}
		name = uniqueAssetName(name, usedNames)
		usedNames[name] = true
		finalTarget := filepath.Join(tempDir, name)
		if err := os.Rename(rawTarget, finalTarget); err != nil {
			return Entry{}, err
		}
		files = append(files, sourceFile{path: finalTarget, relative: name})
	}
	if len(files) == 0 {
		return Entry{}, errors.New("抓取结果中没有可保存的内容")
	}
	input := Import{Title: title, Summary: opts.Summary, Note: opts.Note, Source: source, Tags: opts.Tags}
	for _, file := range files {
		input.Paths = append(input.Paths, file.path)
	}
	return s.importFiles(ctx, input, files)
}

func uniqueAssetName(name string, used map[string]bool) string {
	if !used[name] {
		return name
	}
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 2; ; n++ {
		candidate := fmt.Sprintf("%s-%d%s", stem, n, ext)
		if !used[candidate] {
			return candidate
		}
	}
}

func canonicalURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("链接不能为空")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return "", fmt.Errorf("无效链接: %s", raw)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", fmt.Errorf("只支持 http/https 链接")
	}
	parsed.Fragment = ""
	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	return parsed.String(), nil
}

func (f *fetcher) fetch(ctx context.Context, source string) (*fetchedRemote, error) {
	if ref, ok := xPostRef(source); ok {
		return f.fetchX(ctx, ref)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", fetchUserAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.2")
	response, err := f.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", response.StatusCode)
	}
	contentType := response.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(contentType)
	var peek []byte
	if mediaType == "" {
		var buf [512]byte
		n, readErr := io.ReadFull(response.Body, buf[:])
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			return nil, readErr
		}
		peek = buf[:n]
		mediaType, _, _ = mime.ParseMediaType(http.DetectContentType(peek))
	}
	if !isTextContentType(mediaType) {
		name := directMediaName(source, mediaType)
		kind := mediaTypeLabel(mediaType)
		return &fetchedRemote{
			Title:  name,
			Kind:   "media",
			Source: source,
			Media: []RemoteMedia{{
				Index:       1,
				Name:        name,
				Type:        kind,
				URL:         source,
				ContentType: mediaType,
			}},
		}, nil
	}
	reader := io.Reader(response.Body)
	if len(peek) > 0 {
		reader = io.MultiReader(bytes.NewReader(peek), response.Body)
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxFetchBytes))
	if err != nil {
		return nil, err
	}
	text, title, assets := extractWeb(string(body), contentType, source)
	return &fetchedRemote{Title: title, Kind: "web", Text: text, Source: source, Media: assets}, nil
}

func isTextContentType(mediaType string) bool {
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if strings.HasPrefix(mediaType, "text/") {
		return true
	}
	switch mediaType {
	case "application/xhtml+xml", "application/json", "application/xml", "application/javascript", "application/x-javascript":
		return true
	default:
		return false
	}
}

func mediaTypeLabel(mediaType string) string {
	switch {
	case strings.HasPrefix(mediaType, "image/"):
		return "image"
	case strings.HasPrefix(mediaType, "video/"):
		return "video"
	case strings.HasPrefix(mediaType, "audio/"):
		return "audio"
	default:
		return "file"
	}
}

func directMediaName(source, mediaType string) string {
	parsed, err := url.Parse(source)
	name := ""
	if err == nil {
		base := filepath.Base(strings.TrimRight(parsed.Path, "/"))
		if base != "" && base != "." && base != "/" {
			name = base
		}
	}
	if name == "" {
		name = "media-1"
	}
	if filepath.Ext(name) == "" {
		if ext := extensionFor(mediaType, source); ext != "" {
			name += ext
		}
	}
	return name
}

func (f *fetcher) download(ctx context.Context, source, destination string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", fetchUserAgent)
	response, err := f.client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", response.StatusCode)
	}
	file, err := os.Create(destination)
	if err != nil {
		return "", err
	}
	_, copyErr := io.Copy(file, io.LimitReader(response.Body, maxFetchBytes))
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	return response.Header.Get("Content-Type"), closeErr
}

type xRef struct {
	ID         string
	Handle     string
	URL        string
	MediaIndex int
}

func xPostRef(source string) (xRef, bool) {
	parsed, err := url.Parse(source)
	if err != nil {
		return xRef{}, false
	}
	host := strings.TrimPrefix(strings.ToLower(parsed.Host), "www.")
	switch host {
	case "x.com", "twitter.com", "mobile.x.com", "mobile.twitter.com", "fxtwitter.com", "fixupx.com", "vxtwitter.com":
	default:
		return xRef{}, false
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	var handle, id string
	var rest []string
	switch {
	case len(parts) >= 4 && parts[0] == "i" && parts[1] == "web" && isStatusSegment(parts[2]):
		handle = "i"
		id = parts[3]
		rest = parts[4:]
	case len(parts) >= 3 && isStatusSegment(parts[1]):
		handle = parts[0]
		id = parts[2]
		rest = parts[3:]
	case len(parts) >= 2 && isStatusSegment(parts[0]):
		handle = "i"
		id = parts[1]
		rest = parts[2:]
	default:
		return xRef{}, false
	}
	if !isAllDigits(id) {
		return xRef{}, false
	}
	mediaIndex := 0
	if len(rest) >= 2 && (rest[0] == "photo" || rest[0] == "video") {
		if n, err := strconv.Atoi(rest[1]); err == nil && n >= 1 {
			mediaIndex = n
		}
	}
	canonical := "https://x.com/i/status/" + id
	if handle != "" && handle != "i" {
		canonical = "https://x.com/" + handle + "/status/" + id
	}
	return xRef{ID: id, Handle: handle, URL: canonical, MediaIndex: mediaIndex}, true
}

func isStatusSegment(segment string) bool {
	return segment == "status" || segment == "statuses"
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

type fxV2Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Status  *fxV2Status `json:"status"`
}

type fxV2Status struct {
	Type   string `json:"type"`
	ID     string `json:"id"`
	URL    string `json:"url"`
	Text   string `json:"text"`
	Author struct {
		ScreenName string `json:"screen_name"`
		Name       string `json:"name"`
	} `json:"author"`
	Media   *fxV2Media   `json:"media"`
	Article *fxV2Article `json:"article"`
	Quote   *fxV2Status  `json:"quote"`
}

type fxV2Media struct {
	All    []fxV2MediaItem `json:"all"`
	Photos []fxV2MediaItem `json:"photos"`
	Videos []fxV2MediaItem `json:"videos"`
}

type fxV2MediaItem struct {
	ID           string `json:"id"`
	Type         string `json:"type"`
	URL          string `json:"url"`
	ThumbnailURL string `json:"thumbnail_url"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	AltText      string `json:"altText"`
	Formats      []struct {
		Container string `json:"container"`
		Bitrate   int    `json:"bitrate"`
		URL       string `json:"url"`
	} `json:"formats"`
}

type fxV2Article struct {
	ID            string              `json:"id"`
	Title         string              `json:"title"`
	PreviewText   string              `json:"preview_text"`
	CoverMedia    *fxV2ArticleMedia   `json:"cover_media"`
	Content       *fxV2ArticleContent `json:"content"`
	MediaEntities []fxV2ArticleMedia  `json:"media_entities"`
}

type fxV2ArticleMedia struct {
	ID        string               `json:"id"`
	MediaKey  string               `json:"media_key"`
	MediaID   string               `json:"media_id"`
	MediaInfo fxV2ArticleMediaInfo `json:"media_info"`
}

type fxV2ArticleMediaInfo struct {
	TypeName          string `json:"__typename"`
	Type              string `json:"type"`
	OriginalImgURL    string `json:"original_img_url"`
	OriginalImgWidth  int    `json:"original_img_width"`
	OriginalImgHeight int    `json:"original_img_height"`
	ExtAltText        string `json:"ext_alt_text"`
	MediaURLHTTPS     string `json:"media_url_https"`
	OriginalInfo      struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"original_info"`
	VideoInfo *struct {
		Variants []struct {
			Bitrate     int    `json:"bitrate"`
			ContentType string `json:"content_type"`
			URL         string `json:"url"`
		} `json:"variants"`
	} `json:"video_info"`
}

type fxV2ArticleContent struct {
	Blocks    []fxV2ArticleBlock   `json:"blocks"`
	EntityMap fxV2ArticleEntityMap `json:"entityMap"`
}

type fxV2ArticleBlock struct {
	Key          string `json:"key"`
	Type         string `json:"type"`
	Text         string `json:"text"`
	EntityRanges []struct {
		Key    int `json:"key"`
		Offset int `json:"offset"`
		Length int `json:"length"`
	} `json:"entityRanges"`
	InlineStyleRanges []struct {
		Offset int    `json:"offset"`
		Length int    `json:"length"`
		Style  string `json:"style"`
	} `json:"inlineStyleRanges"`
}

type fxV2ArticleEntity struct {
	Type string `json:"type"`
	Data struct {
		Markdown   string `json:"markdown"`
		TweetID    string `json:"tweetId"`
		URL        string `json:"url"`
		MediaItems []struct {
			LocalMediaID  string `json:"localMediaId"`
			MediaCategory string `json:"mediaCategory"`
			MediaID       string `json:"mediaId"`
		} `json:"mediaItems"`
	} `json:"data"`
}

// fxV2ArticleEntityMap 兼容 fxtwitter v2 的数组格式与标准 Draft.js 对象格式。
type fxV2ArticleEntityMap map[string]fxV2ArticleEntity

func (m *fxV2ArticleEntityMap) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		*m = nil
		return nil
	}
	if trimmed[0] == '[' {
		var entries []struct {
			Key   string            `json:"key"`
			Value fxV2ArticleEntity `json:"value"`
		}
		if err := json.Unmarshal(trimmed, &entries); err != nil {
			return err
		}
		out := make(map[string]fxV2ArticleEntity, len(entries))
		for _, entry := range entries {
			out[entry.Key] = entry.Value
		}
		*m = out
		return nil
	}
	var direct map[string]fxV2ArticleEntity
	if err := json.Unmarshal(trimmed, &direct); err != nil {
		return err
	}
	*m = direct
	return nil
}

func (f *fetcher) fetchX(ctx context.Context, ref xRef) (*fetchedRemote, error) {
	endpoint := fxTwitterEndpoint(ref)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", fetchUserAgent)
	request.Header.Set("Accept", "application/json")
	response, err := f.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fxtwitter HTTP %d", response.StatusCode)
	}
	var payload fxV2Response
	if err := json.NewDecoder(io.LimitReader(response.Body, maxFetchBytes)).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Code != 200 || payload.Status == nil {
		if payload.Message != "" {
			return nil, fmt.Errorf("fxtwitter: %s", payload.Message)
		}
		return nil, fmt.Errorf("fxtwitter: 状态码 %d", payload.Code)
	}
	status := payload.Status
	if status.Type == "tombstone" {
		if status.Text != "" {
			return nil, fmt.Errorf("fxtwitter: 帖子不可访问 (%s)", status.Text)
		}
		return nil, errors.New("fxtwitter: 帖子不可访问")
	}

	source := ref.URL
	if status.Author.ScreenName != "" && status.ID != "" {
		source = "https://x.com/" + strings.ToLower(status.Author.ScreenName) + "/status/" + status.ID
	} else if status.URL != "" {
		source = status.URL
	}

	var selectedMedia []int
	if ref.MediaIndex > 0 {
		selectedMedia = []int{ref.MediaIndex}
	}

	if status.Article != nil {
		return buildXArticle(status, source, selectedMedia), nil
	}
	return buildXPost(status, source, selectedMedia), nil
}

func xAuthorTitle(status *fxV2Status) string {
	if name := strings.TrimSpace(status.Author.Name); name != "" {
		return name + " · X"
	}
	if handle := strings.TrimSpace(status.Author.ScreenName); handle != "" {
		return "@" + handle + " · X"
	}
	return "X"
}

func buildXPost(status *fxV2Status, source string, selectedMedia []int) *fetchedRemote {
	text := strings.TrimSpace(status.Text)
	if status.Quote != nil && status.Quote.Type != "tombstone" {
		if quoteText := strings.TrimSpace(status.Quote.Text); quoteText != "" {
			var quoteBlock strings.Builder
			if status.Quote.Author.ScreenName != "" {
				quoteBlock.WriteString("> 引用 @")
				quoteBlock.WriteString(status.Quote.Author.ScreenName)
				quoteBlock.WriteString(":\n")
			}
			for _, line := range strings.Split(quoteText, "\n") {
				quoteBlock.WriteString("> ")
				quoteBlock.WriteString(line)
				quoteBlock.WriteString("\n")
			}
			if text != "" {
				text += "\n\n" + strings.TrimRight(quoteBlock.String(), "\n")
			} else {
				text = strings.TrimRight(quoteBlock.String(), "\n")
			}
		}
	}
	if text == "" {
		text = source
	}
	return &fetchedRemote{
		Title:         xAuthorTitle(status),
		Kind:          "x_post",
		Text:          text,
		Source:        source,
		Media:         extractXMedia(status.Media),
		SelectedMedia: selectedMedia,
	}
}

func extractXMedia(media *fxV2Media) []RemoteMedia {
	if media == nil {
		return nil
	}
	items := media.All
	if len(items) == 0 {
		items = append(append([]fxV2MediaItem(nil), media.Photos...), media.Videos...)
	}
	var out []RemoteMedia
	for _, item := range items {
		mediaType := item.Type
		if mediaType != "photo" && mediaType != "video" && mediaType != "gif" {
			continue
		}
		mediaURL := bestMediaItemURL(item)
		if mediaURL == "" {
			continue
		}
		index := len(out) + 1
		name := fmt.Sprintf("%s-%d", mediaType, index)
		if ext := extensionFor("", mediaURL); ext != "" {
			name += ext
		}
		out = append(out, RemoteMedia{
			Index:   index,
			Name:    name,
			Type:    mediaType,
			URL:     mediaURL,
			Width:   item.Width,
			Height:  item.Height,
			AltText: strings.TrimSpace(item.AltText),
		})
	}
	return out
}

func bestMediaItemURL(item fxV2MediaItem) string {
	if item.URL != "" {
		return item.URL
	}
	bestBitrate := -1
	bestURL := ""
	for _, format := range item.Formats {
		if format.URL == "" {
			continue
		}
		if format.Container == "mp4" && format.Bitrate >= bestBitrate {
			bestBitrate = format.Bitrate
			bestURL = format.URL
		}
	}
	if bestURL != "" {
		return bestURL
	}
	return item.ThumbnailURL
}

func buildXArticle(status *fxV2Status, source string, selectedMedia []int) *fetchedRemote {
	article := status.Article
	title := strings.TrimSpace(article.Title)
	if title == "" {
		title = xAuthorTitle(status)
	}

	var media []RemoteMedia
	byID := map[string]int{}
	byURL := map[string]int{}
	registerMedia := func(am *fxV2ArticleMedia, preferredBase string) (RemoteMedia, bool) {
		if am == nil {
			return RemoteMedia{}, false
		}
		parsed, ok := parseArticleMedia(*am)
		if !ok {
			return RemoteMedia{}, false
		}
		if existingIdx, found := byURL[parsed.URL]; found {
			return media[existingIdx-1], true
		}
		idx := len(media) + 1
		parsed.Index = idx
		base := preferredBase
		if base == "" {
			base = fmt.Sprintf("%s-%d", parsed.Type, idx)
		}
		if ext := extensionFor(parsed.ContentType, parsed.URL); ext != "" {
			base += ext
		}
		parsed.Name = base
		media = append(media, parsed)
		byURL[parsed.URL] = idx
		for _, key := range []string{am.MediaID, am.ID, am.MediaKey} {
			if key != "" {
				byID[key] = idx
			}
		}
		return parsed, true
	}

	var cover *RemoteMedia
	if registered, ok := registerMedia(article.CoverMedia, "cover"); ok {
		cover = &registered
	}

	entityMediaByID := map[string]*fxV2ArticleMedia{}
	for i := range article.MediaEntities {
		entity := &article.MediaEntities[i]
		for _, key := range []string{entity.MediaID, entity.ID, entity.MediaKey} {
			if key != "" {
				entityMediaByID[key] = entity
			}
		}
	}

	// 按文章块出现顺序注册正文引用的媒体，确保序号与阅读顺序一致。
	if article.Content != nil {
		for _, block := range article.Content.Blocks {
			if block.Type != "atomic" {
				continue
			}
			for _, er := range block.EntityRanges {
				entity, ok := article.Content.EntityMap[strconv.Itoa(er.Key)]
				if !ok || entity.Type != "MEDIA" {
					continue
				}
				for _, item := range entity.Data.MediaItems {
					if am, found := entityMediaByID[item.MediaID]; found {
						registerMedia(am, "")
					} else if am, found := entityMediaByID[item.LocalMediaID]; found {
						registerMedia(am, "")
					}
				}
			}
		}
	}
	// 兜底收录未被块引用的文章媒体。
	for i := range article.MediaEntities {
		registerMedia(&article.MediaEntities[i], "")
	}

	render := func(selected map[int]bool) string {
		mediaTarget := func(m RemoteMedia) string {
			if selected == nil || selected[m.Index] {
				return m.Name
			}
			return m.URL
		}
		var parts []string
		if article.Title != "" {
			parts = append(parts, "# "+strings.TrimSpace(article.Title))
		}
		if cover != nil {
			alt := cover.AltText
			if alt == "" {
				alt = title
			}
			parts = append(parts, fmt.Sprintf("![%s](%s)", escapeMarkdownAlt(alt), mediaTarget(*cover)))
		}
		if article.Content != nil && len(article.Content.Blocks) > 0 {
			orderedCount := 0
			for _, block := range article.Content.Blocks {
				if block.Type != "ordered-list-item" {
					orderedCount = 0
				}
				switch block.Type {
				case "header-one":
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, "# "+line)
					}
				case "header-two":
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, "## "+line)
					}
				case "header-three":
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, "### "+line)
					}
				case "blockquote":
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, "> "+line)
					}
				case "code-block":
					parts = append(parts, "```\n"+block.Text+"\n```")
				case "unordered-list-item":
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, "- "+line)
					}
				case "ordered-list-item":
					orderedCount++
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, fmt.Sprintf("%d. %s", orderedCount, line))
					}
				case "atomic":
					for _, er := range block.EntityRanges {
						entity, ok := article.Content.EntityMap[strconv.Itoa(er.Key)]
						if !ok {
							continue
						}
						switch entity.Type {
						case "MARKDOWN":
							if md := strings.TrimSpace(entity.Data.Markdown); md != "" {
								parts = append(parts, md)
							}
						case "MEDIA":
							for _, item := range entity.Data.MediaItems {
								idx := byID[item.MediaID]
								if idx == 0 {
									idx = byID[item.LocalMediaID]
								}
								if idx > 0 && idx <= len(media) {
									m := media[idx-1]
									alt := m.AltText
									if alt == "" {
										alt = m.Name
									}
									if m.Type == "photo" || m.Type == "image" {
										parts = append(parts, fmt.Sprintf("![%s](%s)", escapeMarkdownAlt(alt), mediaTarget(m)))
									} else {
										parts = append(parts, fmt.Sprintf("[%s](%s)", escapeMarkdownAlt(alt), mediaTarget(m)))
									}
								}
							}
						case "TWEET":
							if entity.Data.TweetID != "" {
								parts = append(parts, "https://x.com/i/status/"+entity.Data.TweetID)
							}
						case "DIVIDER":
							parts = append(parts, "---")
						}
					}
				default:
					if line := renderInlineText(block, article.Content.EntityMap); line != "" {
						parts = append(parts, line)
					}
				}
			}
		} else if preview := strings.TrimSpace(article.PreviewText); preview != "" {
			parts = append(parts, preview)
		} else if fallback := strings.TrimSpace(status.Text); fallback != "" {
			parts = append(parts, fallback)
		}
		rendered := strings.TrimSpace(strings.Join(parts, "\n\n"))
		if rendered == "" {
			return source
		}
		return rendered
	}

	return &fetchedRemote{
		Title:         title,
		Kind:          "x_article",
		Text:          render(nil),
		Source:        source,
		Media:         media,
		SelectedMedia: selectedMedia,
		renderText:    render,
	}
}

func parseArticleMedia(am fxV2ArticleMedia) (RemoteMedia, bool) {
	info := am.MediaInfo
	if info.OriginalImgURL != "" {
		return RemoteMedia{
			Type:    "photo",
			URL:     info.OriginalImgURL,
			Width:   info.OriginalImgWidth,
			Height:  info.OriginalImgHeight,
			AltText: strings.TrimSpace(info.ExtAltText),
		}, true
	}
	if info.VideoInfo != nil {
		bestBitrate := -1
		bestURL := ""
		bestType := ""
		for _, variant := range info.VideoInfo.Variants {
			if variant.URL == "" {
				continue
			}
			if strings.Contains(variant.ContentType, "mp4") && variant.Bitrate >= bestBitrate {
				bestBitrate = variant.Bitrate
				bestURL = variant.URL
				bestType = variant.ContentType
			}
		}
		if bestURL == "" && info.MediaURLHTTPS != "" {
			bestURL = info.MediaURLHTTPS
		}
		if bestURL != "" {
			mediaType := "video"
			if info.Type == "animated_gif" || info.TypeName == "ApiGif" {
				mediaType = "gif"
			}
			return RemoteMedia{
				Type:        mediaType,
				URL:         bestURL,
				Width:       info.OriginalInfo.Width,
				Height:      info.OriginalInfo.Height,
				AltText:     strings.TrimSpace(info.ExtAltText),
				ContentType: bestType,
			}, true
		}
	}
	if info.MediaURLHTTPS != "" {
		return RemoteMedia{
			Type:    "photo",
			URL:     info.MediaURLHTTPS,
			Width:   info.OriginalInfo.Width,
			Height:  info.OriginalInfo.Height,
			AltText: strings.TrimSpace(info.ExtAltText),
		}, true
	}
	return RemoteMedia{}, false
}

func renderInlineText(block fxV2ArticleBlock, entityMap fxV2ArticleEntityMap) string {
	text := strings.TrimSpace(block.Text)
	if text == "" {
		return ""
	}
	if len(block.EntityRanges) == 0 || len(entityMap) == 0 {
		return text
	}
	type linkSpan struct {
		start int
		end   int
		url   string
	}
	units := utf16.Encode([]rune(block.Text))
	var spans []linkSpan
	for _, er := range block.EntityRanges {
		entity, ok := entityMap[strconv.Itoa(er.Key)]
		if !ok || entity.Type != "LINK" || entity.Data.URL == "" {
			continue
		}
		start, end := er.Offset, er.Offset+er.Length
		if start < 0 || end <= start || end > len(units) {
			continue
		}
		spans = append(spans, linkSpan{start: start, end: end, url: entity.Data.URL})
	}
	if len(spans) == 0 {
		return text
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	var out strings.Builder
	cursor := 0
	for _, span := range spans {
		if span.start < cursor {
			continue
		}
		out.WriteString(string(utf16.Decode(units[cursor:span.start])))
		label := string(utf16.Decode(units[span.start:span.end]))
		out.WriteString("[")
		out.WriteString(label)
		out.WriteString("](")
		out.WriteString(span.url)
		out.WriteString(")")
		cursor = span.end
	}
	out.WriteString(string(utf16.Decode(units[cursor:])))
	return strings.TrimSpace(out.String())
}

func escapeMarkdownAlt(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "[", "\\[")
	s = strings.ReplaceAll(s, "]", "\\]")
	return strings.TrimSpace(s)
}

var (
	titlePattern = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	scriptStyle  = regexp.MustCompile(`(?is)<(?:script|style|noscript|svg|template)[^>]*>.*?</(?:script|style|noscript|svg|template)>`)
	tagPattern   = regexp.MustCompile(`(?is)<[^>]+>`)
	spacePattern = regexp.MustCompile(`[ \t\f\v]+`)
	imagePattern = regexp.MustCompile(`(?is)<img\b[^>]*\bsrc=["']([^"']+)["'][^>]*>`)
	metaTitle    = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)=["']og:title["'][^>]+content=["']([^"']+)["']`)
	metaDesc     = regexp.MustCompile(`(?is)<meta[^>]+(?:property|name)=["'](?:og:description|description)["'][^>]+content=["']([^"']+)["']`)
)

func extractWeb(body, contentType, source string) (text, title string, assets []RemoteMedia) {
	if strings.Contains(contentType, "text/plain") || (!strings.Contains(contentType, "html") && !strings.Contains(body, "<html")) {
		return body, filepath.Base(source), nil
	}
	if match := metaTitle.FindStringSubmatch(body); len(match) > 1 {
		title = html.UnescapeString(strings.TrimSpace(match[1]))
	}
	if title == "" {
		if match := titlePattern.FindStringSubmatch(body); len(match) > 1 {
			title = html.UnescapeString(strings.TrimSpace(match[1]))
		}
	}
	body = scriptStyle.ReplaceAllString(body, " ")
	for _, match := range imagePattern.FindAllStringSubmatch(body, 20) {
		ref, err := url.Parse(strings.TrimSpace(match[1]))
		if err != nil {
			continue
		}
		base, err := url.Parse(source)
		if err != nil {
			continue
		}
		absolute := base.ResolveReference(ref)
		if absolute.Scheme != "http" && absolute.Scheme != "https" {
			continue
		}
		idx := len(assets) + 1
		name := fmt.Sprintf("image-%d", idx)
		if ext := extensionFor("", absolute.String()); ext != "" {
			name += ext
		}
		assets = append(assets, RemoteMedia{
			Index: idx,
			Name:  name,
			Type:  "image",
			URL:   absolute.String(),
		})
	}
	if match := metaDesc.FindStringSubmatch(body); len(match) > 1 {
		text = html.UnescapeString(strings.TrimSpace(match[1])) + "\n\n"
	}
	body = tagPattern.ReplaceAllString(body, "\n")
	body = html.UnescapeString(body)
	lines := strings.Split(body, "\n")
	var clean []string
	for _, line := range lines {
		line = strings.TrimSpace(spacePattern.ReplaceAllString(line, " "))
		if line != "" {
			clean = append(clean, line)
		}
	}
	text += strings.Join(clean, "\n")
	return text, title, assets
}

func extensionFor(contentType, source string) string {
	if parsed, err := url.Parse(source); err == nil {
		if ext := filepath.Ext(parsed.Path); ext != "" && len(ext) <= 8 {
			return strings.ToLower(ext)
		}
		if format := strings.ToLower(strings.TrimSpace(parsed.Query().Get("format"))); isSafeExtToken(format) {
			return "." + format
		}
	}
	if contentType != "" {
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil {
			mediaType = strings.TrimSpace(strings.Split(contentType, ";")[0])
		}
		switch strings.ToLower(mediaType) {
		case "image/jpeg":
			return ".jpg"
		case "image/png":
			return ".png"
		case "image/webp":
			return ".webp"
		case "image/gif":
			return ".gif"
		case "image/avif":
			return ".avif"
		case "video/mp4":
			return ".mp4"
		case "video/webm":
			return ".webm"
		case "audio/mpeg":
			return ".mp3"
		case "audio/mp4":
			return ".m4a"
		case "application/pdf":
			return ".pdf"
		}
		if ext, err := mime.ExtensionsByType(mediaType); err == nil && len(ext) > 0 {
			return ext[0]
		}
	}
	return ""
}

func isSafeExtToken(token string) bool {
	if len(token) == 0 || len(token) > 6 {
		return false
	}
	for _, r := range token {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
