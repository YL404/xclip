package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

type Preview struct {
	Poster   bool    `json:"poster"`
	Duration float64 `json:"duration"`
}

// 视频封面由系统原生媒体框架解码，Go 仅按已验证附件的内容哈希保存可重建缓存。
func (r *Runtime) previewPathForAsset(path, name string) (string, error) {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov", ".m4v", ".webm", ".mkv", ".avi":
	default:
		return "", fmt.Errorf("此附件不支持视频封面")
	}
	return filepath.Join(r.root, "cache", "previews", filepath.Base(path)+"-v1"), nil
}

func (r *Runtime) previewPath(ctx context.Context, id string) (string, error) {
	path, name, err := r.serve(ctx, id)
	if err != nil {
		return "", err
	}
	return r.previewPathForAsset(path, name)
}

func (l *Library) Preview(ctx context.Context, id string) (Preview, error) {
	path, err := l.runtime.previewPath(ctx, id)
	if err != nil {
		return Preview{}, err
	}
	data, err := os.ReadFile(path + ".json")
	var preview Preview
	if err != nil || json.Unmarshal(data, &preview) != nil {
		return Preview{}, nil
	}
	if _, err := os.Stat(path + ".jpg"); err != nil {
		return Preview{}, nil
	}
	return preview, nil
}

func (l *Library) CachePreview(ctx context.Context, id, poster string, duration float64) error {
	path, err := l.runtime.previewPath(ctx, id)
	if err != nil {
		return err
	}
	if duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) {
		return fmt.Errorf("视频时长无效")
	}
	const prefix = "data:image/jpeg;base64,"
	if len(poster) > 2*1024*1024 || !strings.HasPrefix(poster, prefix) {
		return fmt.Errorf("封面必须为不超过 2 MB 的 JPEG 图片")
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(poster, prefix))
	if err != nil {
		return fmt.Errorf("封面编码无效")
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width > 1280 || config.Height > 1280 {
		return fmt.Errorf("封面尺寸或格式无效")
	}
	if _, err := jpeg.Decode(bytes.NewReader(data)); err != nil {
		return fmt.Errorf("封面图片不完整")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	metadata, err := json.Marshal(Preview{Poster: true, Duration: duration})
	if err != nil {
		return err
	}
	for _, file := range []struct {
		suffix string
		data   []byte
	}{{".jpg", data}, {".json", metadata}} {
		if err := writePreview(path+file.suffix, file.data); err != nil {
			return err
		}
	}
	return nil
}

// VideoPreviewAsset 读取或使用系统原生媒体框架生成视频缩略图缓存，返回 JPEG 路径与时长（秒）。
func (r *Runtime) VideoPreviewAsset(ctx context.Context, id string) (posterPath string, duration float64, err error) {
	base, err := r.previewPath(ctx, id)
	if err != nil {
		return "", 0, err
	}
	jpgPath := base + ".jpg"
	metaPath := base + ".json"
	if data, readErr := os.ReadFile(metaPath); readErr == nil {
		var preview Preview
		if json.Unmarshal(data, &preview) == nil && preview.Poster {
			if _, statErr := os.Stat(jpgPath); statErr == nil {
				return jpgPath, preview.Duration, nil
			}
		}
	}

	mediaPath, err := r.ReadOnlyAssetCopy(ctx, id)
	if err != nil {
		return "", 0, err
	}
	reader, err := video.NewReader(mediaPath, video.ReaderOptions{MaxWidth: 640, MaxHeight: 640})
	if err != nil {
		return "", 0, err
	}
	defer reader.Close()

	dur := reader.Duration()
	duration = dur.Seconds()
	candidates := videoPosterTimestamps(dur)
	var frame *ui.YUVImage
	var lastErr error
	for _, at := range candidates {
		f, _, ferr := reader.Frame(at)
		if ferr != nil || f == nil {
			lastErr = ferr
			continue
		}
		frame = f
		if !isNearBlackFrame(f) {
			break
		}
	}
	if frame == nil {
		return "", duration, lastErr
	}
	rgba := yuvToRGBA(frame)
	if rgba == nil {
		return "", duration, fmt.Errorf("无法解码视频封面帧")
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, rgba, &jpeg.Options{Quality: 84}); err != nil {
		return "", duration, err
	}
	if err := os.MkdirAll(filepath.Dir(base), 0o700); err != nil {
		return "", duration, err
	}
	metadata, err := json.Marshal(Preview{Poster: true, Duration: duration})
	if err != nil {
		return "", duration, err
	}
	if err := writePreview(jpgPath, buf.Bytes()); err != nil {
		return "", duration, err
	}
	if err := writePreview(metaPath, metadata); err != nil {
		return "", duration, err
	}
	return jpgPath, duration, nil
}

func videoPosterTimestamps(dur time.Duration) []time.Duration {
	if dur <= 0 {
		return []time.Duration{0}
	}
	capAt := func(d time.Duration) time.Duration {
		if d < 0 {
			return 0
		}
		if d > dur-100*time.Millisecond && dur > 200*time.Millisecond {
			return dur - 100*time.Millisecond
		}
		return d
	}
	primary := dur / 3
	if primary > 10*time.Second {
		primary = 10 * time.Second
	}
	raw := []time.Duration{
		capAt(primary),
		capAt(dur / 2),
		capAt(dur / 5),
		capAt(time.Second),
		0,
	}
	out := make([]time.Duration, 0, len(raw))
	for _, t := range raw {
		dup := false
		for _, prev := range out {
			if prev == t {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, t)
		}
	}
	return out
}

func isNearBlackFrame(src *ui.YUVImage) bool {
	if src == nil || src.Width <= 0 || src.Height <= 0 || len(src.Planes[0]) == 0 {
		return true
	}
	yPlane := src.Planes[0]
	stride := src.Strides[0]
	if stride == 0 {
		stride = src.Width
	}
	stepX := max(1, src.Width/16)
	stepY := max(1, src.Height/16)
	var sum, count uint64
	for y := 0; y < src.Height; y += stepY {
		row := y * stride
		for x := 0; x < src.Width; x += stepX {
			if idx := row + x; idx < len(yPlane) {
				sum += uint64(yPlane[idx])
				count++
			}
		}
	}
	if count == 0 {
		return true
	}
	// Y 分量在 studio range 下纯黑约 16，均值低于 22 视为几乎全黑帧
	return sum/count < 22
}

func yuvToRGBA(src *ui.YUVImage) *image.RGBA {
	if src == nil || src.Width <= 0 || src.Height <= 0 || len(src.Planes[0]) == 0 {
		return nil
	}
	w, h := src.Width, src.Height
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	yPlane, yStride := src.Planes[0], src.Strides[0]
	uPlane, uStride := src.Planes[1], src.Strides[1]
	vPlane, vStride := src.Planes[2], src.Strides[2]
	if yStride == 0 {
		yStride = w
	}

	var kr, kb float64
	switch src.Matrix {
	case ui.BT709:
		kr, kb = 0.2126, 0.0722
	case ui.BT2020:
		kr, kb = 0.2627, 0.0593
	default:
		kr, kb = 0.299, 0.114
	}
	kg := 1 - kr - kb
	rCoeff := 2 * (1 - kr)
	bCoeff := 2 * (1 - kb)
	gRCoeff := -2 * kr * (1 - kr) / kg
	gBCoeff := -2 * kb * (1 - kb) / kg

	clampByte := func(v float64) uint8 {
		if v <= 0 {
			return 0
		}
		if v >= 255 {
			return 255
		}
		return uint8(v + 0.5)
	}

	for y := 0; y < h; y++ {
		yRow := y * yStride
		cRow := y / 2
		for x := 0; x < w; x++ {
			yi := yRow + x
			if yi >= len(yPlane) {
				continue
			}
			yv := float64(yPlane[yi])
			var cb, cr float64
			if src.Format == ui.NV12 {
				ci := cRow*uStride + (x/2)*2
				if ci+1 < len(uPlane) {
					cb = float64(uPlane[ci]) - 128
					cr = float64(uPlane[ci+1]) - 128
				}
			} else {
				uiIdx := cRow*uStride + x/2
				viIdx := cRow*vStride + x/2
				if uiIdx < len(uPlane) && viIdx < len(vPlane) {
					cb = float64(uPlane[uiIdx]) - 128
					cr = float64(vPlane[viIdx]) - 128
				}
			}
			if !src.FullRange {
				yv = (yv - 16) * (255.0 / 219.0)
				cb *= 255.0 / 224.0
				cr *= 255.0 / 224.0
			}
			rVal := yv + rCoeff*cr
			gVal := yv + gRCoeff*cr + gBCoeff*cb
			bVal := yv + bCoeff*cb
			off := dst.PixOffset(x, y)
			dst.Pix[off+0] = clampByte(rVal)
			dst.Pix[off+1] = clampByte(gVal)
			dst.Pix[off+2] = clampByte(bVal)
			dst.Pix[off+3] = 255
		}
	}
	return dst
}

func writePreview(path string, data []byte) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".preview-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

// quickLookPath 为无扩展名的内容寻址原件准备带原始文件名的只读缓存副本，避免 Quick Look 修改库内原件。
func (r *Runtime) quickLookPath(ctx context.Context, assetID string) (string, error) {
	source, name, err := r.serve(ctx, assetID)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(source)
	if err != nil {
		return "", err
	}
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if base == "" || base == "." || base == ".." {
		base = filepath.Base(source)
	}
	target := filepath.Join(r.root, "cache", "quicklook", filepath.Base(source), base)
	if existing, err := os.Stat(target); err == nil && existing.Mode().IsRegular() && existing.Size() == info.Size() {
		return target, nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", err
	}
	if err := copyReadOnly(source, target); err != nil {
		return "", err
	}
	return target, nil
}

func copyReadOnly(source, target string) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	temp, err := os.CreateTemp(filepath.Dir(target), ".ql-*")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	_, copyErr := io.Copy(temp, input)
	chmodErr := temp.Chmod(0o400)
	closeErr := temp.Close()
	if copyErr != nil {
		return copyErr
	}
	if chmodErr != nil {
		return chmodErr
	}
	if closeErr != nil {
		return closeErr
	}
	_ = os.Chmod(target, 0o600)
	return os.Rename(tempPath, target)
}
