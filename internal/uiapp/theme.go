package uiapp

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThemeMode 表示用户选择的外观模式。
type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
)

func (m ThemeMode) Label() string {
	switch m {
	case ThemeLight:
		return "浅色模式"
	case ThemeDark:
		return "深色模式"
	default:
		return "跟随系统"
	}
}

func (m ThemeMode) Next() ThemeMode {
	switch m {
	case ThemeSystem:
		return ThemeLight
	case ThemeLight:
		return ThemeDark
	default:
		return ThemeSystem
	}
}

// 遵循 Operate + Read 色彩层级：克制中性灰阶 + 钢靛主强调色，明暗两套独立标定亮度阶梯与对比度。
var (
	colCanvasSubtle = s.LightDark(s.Hex("#EEF0F5"), s.Hex("#181A1F"))
	colCardBg       = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#1E2025"))
	colCardHover    = s.LightDark(s.Hex("#F8F9FC"), s.Hex("#24272F"))
	colCoverBg      = s.LightDark(s.Hex("#EAECEF"), s.Hex("#15171C"))
	colPaperBg      = s.LightDark(s.Hex("#F3F5F9"), s.Hex("#171A20"))
	colCodeBg       = s.LightDark(s.Hex("#181B20"), s.Hex("#111317"))
	colCodeText     = s.Hex("#DCE2EC")
	colCodeMuted    = s.Hex("#8E9AAE")
	colAccentSoft   = s.LightDark(s.Hex("#E1E9F6"), s.Hex("#223047"))
	colAccentSoftHv = s.LightDark(s.Hex("#D3E0F4"), s.Hex("#2B3D59"))
	colChipBg       = s.LightDark(s.Hex("#ECEEF2"), s.Hex("#252830"))
	colChipHover    = s.LightDark(s.Hex("#E1E4EB"), s.Hex("#2E323C"))
	colLineSubtle   = s.LightDark(s.RGBA(23, 25, 28, 0.08), s.RGBA(255, 255, 255, 0.08))
	colLineCard     = s.LightDark(s.RGBA(23, 25, 28, 0.11), s.RGBA(255, 255, 255, 0.11))
	colMediaInset   = s.LightDark(s.RGBA(0, 0, 0, 0.10), s.RGBA(255, 255, 255, 0.10))
	colOverlayPill  = s.RGBA(14, 17, 22, 0.74)
	colOverlayText  = s.Hex("#FFFFFF")
	colDropScrim    = s.LightDark(s.RGBA(54, 75, 115, 0.10), s.RGBA(143, 176, 224, 0.14))
	colWarningBg    = s.LightDark(s.Hex("#F9EFE0"), s.Hex("#352A1B"))
	colWarningText  = s.LightDark(s.Hex("#8A540E"), s.Hex("#F0BE73"))
	colPendingDot   = s.LightDark(s.Hex("#C97A16"), s.Hex("#EAB86C"))
	colDangerSoft   = s.LightDark(s.Hex("#F9E7E4"), s.Hex("#3A201D"))
	colMatchBg      = s.LightDark(s.Hex("#F7E7B4"), s.Hex("#4A3F1C"))
	colMatchText    = s.LightDark(s.Hex("#17191C"), s.Hex("#F7E8B5"))
)

// NewLightTheme 构建浅色原生主题（清晰亮度分层，正文对比度 > 12:1，次级文案 > 6.5:1）。
func NewLightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = s.Hex("#F6F7F9")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#ECEEF2")
	t.SurfacePressed = s.Hex("#E1E4EB")
	t.Border = s.Hex("#D9DCE3")
	t.BorderStrong = s.Hex("#BFC5D0")
	t.Text = s.Hex("#17191C")
	t.TextMuted = s.Hex("#555B66")
	t.Accent = s.Hex("#364B73")
	t.AccentHover = s.Hex("#2C3E60")
	t.AccentPressed = s.Hex("#23324E")
	t.AccentText = s.Hex("#FFFFFF")
	t.InactiveAccent = s.Hex("#8A909B")
	t.Selection = s.RGBA(54, 75, 115, 0.18)
	t.Focus = s.Hex("#364B73")
	t.Danger = s.Hex("#B53D2A")
	t.Warning = s.Hex("#9B6112")
	t.Success = s.Hex("#237448")
	t.Inverse = s.Hex("#1C1F26")
	t.InverseText = s.Hex("#F6F7F9")
	t.Radius = 7
	t.FontSize = 13.5
	t.Spacing = 4
	return t
}

// NewDarkTheme 构建深色原生主题（显式亮度阶梯，正文略低于纯白以防晕光）。
func NewDarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = s.Hex("#141518")
	t.Surface = s.Hex("#1E2025")
	t.SurfaceHover = s.Hex("#272A31")
	t.SurfacePressed = s.Hex("#30343D")
	t.Border = s.Hex("#2D3038")
	t.BorderStrong = s.Hex("#424754")
	t.Text = s.Hex("#E9ECF1")
	t.TextMuted = s.Hex("#9AA1AE")
	t.Accent = s.Hex("#8FB0E0")
	t.AccentHover = s.Hex("#A4C0E8")
	t.AccentPressed = s.Hex("#789ED4")
	t.AccentText = s.Hex("#10141C")
	t.InactiveAccent = s.Hex("#5E6470")
	t.Selection = s.RGBA(143, 176, 224, 0.24)
	t.Focus = s.Hex("#8FB0E0")
	t.Danger = s.Hex("#E58B7B")
	t.Warning = s.Hex("#EAB86C")
	t.Success = s.Hex("#6DC493")
	t.Inverse = s.Hex("#ECEFF4")
	t.InverseText = s.Hex("#141518")
	t.Radius = 7
	t.FontSize = 13.5
	t.Spacing = 4
	return t
}

// 共享布局与动效常量（Operate 模式：克制、快速、无多余装饰）。
const (
	titleBarHeight = 52
	sidebarWidth   = 224
)

var (
	// 仅对侧栏折叠这类偶发容器切换使用自然 ease-out 过渡；高频键盘操作不做动画。
	sidebarSlide = &ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
		Size:      true,
		Pose:      true,
	}

	stRootRow      = s.Of(s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	stMainColumn   = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Background(s.Palette.Background))
	stVerticalLine = s.Of(s.Width(1), s.NoShrink(true), s.Background(colLineSubtle))
	stHorizLine    = s.Of(s.Height(1), s.Width(s.Fill), s.NoShrink(true), s.Background(colLineSubtle))

	stIconBtn = s.Of(
		s.Width(30), s.Height(30), s.Radius(6),
		s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)

	stSoftBtn = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
		s.Height(30), s.Padding(0, 10), s.Radius(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.BorderStrong)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)

	stSoftBtnActive = s.Of(
		stSoftBtn,
		s.Background(colAccentSoft),
		s.BorderColor(s.Palette.Accent),
		s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(colAccentSoftHv), s.BorderColor(s.Palette.Accent)),
	)

	stDangerBtn = s.Of(
		stSoftBtn,
		s.TextColor(s.Palette.Danger),
		s.Hover(s.Background(colDangerSoft), s.BorderColor(s.Palette.Danger)),
	)

	stMutedLabel = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	stTinyLabel  = s.Of(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
	stTabular    = s.FontFeatures("tnum")
)
