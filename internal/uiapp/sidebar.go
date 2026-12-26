package uiapp

import (
	"fmt"
	"slices"
	"strings"

	"github.com/YL404/xclip/internal/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const collapsedTagLimit = 10

var (
	stSideClip = s.Of(
		s.Direction(s.Horizontal), s.Width(sidebarWidth), s.NoShrink(true),
		s.Align(s.Stretch), s.Overflow(s.Clip), ui.Animate(sidebarSlide),
	)
	stSideClipHidden = s.Of(stSideClip, s.Width(0))
	stSideInner      = s.Of(s.Width(sidebarWidth), s.NoShrink(true), s.Height(s.Fill), ui.Animate(sidebarSlide))
	stSideHidden     = s.X(-sidebarWidth)

	stNavItem = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(9),
		s.Width(s.Fill), s.Height(34), s.Padding(0, 10), s.Radius(7),
		s.FontSize(13), s.TextColor(s.Palette.Text),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	stNavItemActive = s.Of(
		stNavItem,
		s.Background(colAccentSoft),
		s.TextColor(s.Palette.Accent),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(colAccentSoftHv)),
	)
	stNavItemInactiveWin = s.Of(
		stNavItem,
		s.Background(s.Palette.SurfaceHover),
		s.TextColor(s.Palette.TextMuted),
		s.FontWeight(s.Semibold),
	)

	stTagRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Width(s.Fill), s.Height(30), s.Padding(0, 10), s.Radius(6),
		s.FontSize(12.5), s.TextColor(s.Palette.Text),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	stTagRowActive = s.Of(
		stTagRow,
		s.Background(colAccentSoft),
		s.TextColor(s.Palette.Accent),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(colAccentSoftHv)),
	)
	stTagRowInactiveWin = s.Of(
		stTagRow,
		s.Background(s.Palette.SurfaceHover),
		s.TextColor(s.Palette.TextMuted),
		s.FontWeight(s.Semibold),
	)

	stTagDot = s.Of(
		s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
		s.Background(s.Palette.TextMuted), s.Opacity(0.5),
	)
	stTagDotActive = s.Of(
		s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
		s.Background(s.Palette.Accent),
	)

	stSideHeading = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.Padding(14, 10, 6, 10),
	)
	stSideHeadingText = s.Of(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	stSideToggleLink  = s.Of(
		s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), s.Padding(2, 6), s.Radius(5),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)),
	)
	stSideFooter = s.Of(
		s.Padding(10, 12, 12, 12), s.Gap(8), s.NoShrink(true),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(colLineSubtle),
	)
	stCountBadge = s.Of(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted), stTabular, s.NoShrink(true))
)

func (a *App) sidebarPane(vibrant ui.Reader[bool], bar ui.Reader[ui.TitleBar], activeWin ui.Reader[bool]) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if a.sidebarCollapsed.Get() {
			return stSideClipHidden
		}
		return stSideClip
	})).Children(func() {
		ui.Column().Style(s.Dynamic(func() s.Attr {
			st := stSideInner
			if !vibrant.Get() {
				st = s.Of(st, s.Background(colCanvasSubtle))
			}
			if a.sidebarCollapsed.Get() {
				st = s.Of(st, stSideHidden)
			}
			return st
		})).Children(func() {
			// 顶部标题栏区：避开 macOS 红绿灯按钮，支持拖拽窗口。
			ui.Row().Style(s.Dynamic(func() s.Attr {
				left := bar.Get().Left
				if left < 12 {
					left = 14
				} else {
					left += 12
				}
				return s.Of(
					s.Height(titleBarHeight), s.NoShrink(true), s.Align(s.Center),
					s.Gap(8), s.Padding(0, 14, 0, left),
				)
			})).DragWindow().Children(func() {
				if a.brandIcon != nil {
					ui.Image(a.brandIcon).Fit(ui.Cover).Style(s.Width(22), s.Height(22), s.Radius(5), s.NoShrink(true))
				}
				ui.Text("XClip").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.NoWrap(true))
			})

			// 主范围导航：全部内容 / 最近查看 / 待提炼
			ui.Column().Style(s.Padding(4, 10, 0, 10), s.Gap(2), s.NoShrink(true)).Children(func() {
				a.navScopeButton(
					"全部内容", "square.grid.2x2", svgGrid,
					func() bool { return a.scope.Get() == ScopeAll && len(a.selectedTags.Get()) == 0 },
					func() int { return len(a.catalog.Get()) },
					activeWin,
					a.ResetBrowse,
				)
				a.navScopeButton(
					"最近查看", "clock", svgClock,
					func() bool { return a.scope.Get() == ScopeRecent },
					func() int {
						hist := a.history.Get()
						if len(hist) == 0 {
							return 0
						}
						set := make(map[string]struct{}, len(hist))
						for _, id := range hist {
							set[id] = struct{}{}
						}
						n := 0
						for _, e := range a.catalog.Get() {
							if _, ok := set[e.ID]; ok {
								n++
							}
						}
						return n
					},
					activeWin,
					func() { a.SelectScope(ScopeRecent) },
				)
				a.navScopeButton(
					"待提炼", "doc.text", svgDoc,
					func() bool { return a.scope.Get() == ScopePending },
					func() int {
						n := 0
						for _, e := range a.catalog.Get() {
							if strings.TrimSpace(e.Summary) == "" {
								n++
							}
						}
						return n
					},
					activeWin,
					func() { a.SelectScope(ScopePending) },
				)
			})

			// 标签列表区（可滚动、多选）
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Padding(4, 10, 0, 10)).Children(func() {
				ui.Row().Style(stSideHeading).Children(func() {
					ui.Text("标签").Style(stSideHeadingText)
					ui.Show(func() bool { return len(a.tags.Get()) > collapsedTagLimit }, func() {
						ui.Box().Style(stSideToggleLink).
							Role(ui.RoleButton).Focusable().
							Label("展开或收起全部标签").
							OnClick(a.ToggleTagsExpanded).
							Children(func() {
								ui.Text(func() string {
									if a.tagsExpanded.Get() {
										return "收起"
									}
									return fmt.Sprintf("全部 %d", len(a.tags.Get()))
								}).Style(stTabular)
							})
					})
				})

				ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Gap(2), s.Padding(0, 0, 8, 0)).Children(func() {
						displayedTags := func() []core.Tag {
							all := a.tags.Get()
							if a.tagsExpanded.Get() || len(all) <= collapsedTagLimit {
								return all
							}
							sel := a.selectedTags.Get()
							out := make([]core.Tag, 0, collapsedTagLimit+len(sel))
							out = append(out, all[:collapsedTagLimit]...)
							for _, t := range all[collapsedTagLimit:] {
								if slices.Contains(sel, t.Slug) {
									out = append(out, t)
								}
							}
							return out
						}

						ui.For(displayedTags, func(t core.Tag) string { return t.Slug }, func(t core.Tag) {
							slug := t.Slug
							name := t.Name
							count := t.Count
							ui.Box().
								Style(s.Dynamic(func() s.Attr {
									selected := slices.Contains(a.selectedTags.Get(), slug)
									if !selected {
										return stTagRow
									}
									if !activeWin.Get() {
										return stTagRowInactiveWin
									}
									return stTagRowActive
								})).
								Role(ui.RoleButton).Focusable().
								Label(name).
								OnClick(func() { a.ToggleTag(slug) }).
								ContextMenu(func(m *ui.Menu) {
									m.Item("仅看此标签").OnClick(func() {
										a.scope.Set(ScopeAll)
										a.selectedTags.Set([]string{slug})
									})
									m.Item("复制标签标识 " + slug).OnClick(func() {
										a.CopyText(slug, "标签标识")
									})
									if len(a.selectedTags.Peek()) > 0 {
										m.Separator()
										m.Item("清除标签筛选").OnClick(func() {
											a.selectedTags.Set(nil)
										})
									}
								}).
								Children(func() {
									ui.Box().Style(s.Dynamic(func() s.Attr {
										if slices.Contains(a.selectedTags.Get(), slug) && activeWin.Get() {
											return stTagDotActive
										}
										return stTagDot
									}))
									ui.Text(name).Style(s.Grow(1), s.SingleLine(true))
									ui.Text(itoa(count)).Style(stCountBadge)
								})
						})
					})
				})
			})

			// 侧栏底部：本地状态与实用工具栏
			ui.Column().Style(stSideFooter).Children(func() {
				ui.Text(func() string {
					total := uniqueContentBytes(a.catalog.Get())
					return fmt.Sprintf("仅存本地，共 %s", formatBytes(total))
				}).Style(s.Of(stTinyLabel, stTabular, s.NoWrap(true)))

				ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
					a.sideToolButton("刷新内容库", "arrow.clockwise", svgRefresh, func() {
						a.media.Clear()
						a.Refresh(true)
						a.toast("正在刷新内容库")
					})

					ui.Box().Style(stIconBtn).
						Role(ui.RoleButton).Focusable().
						Label(func() string { return "切换外观：" + a.themeMode.Get().Label() }).
						Tooltip(func() string { return "外观：" + a.themeMode.Get().Label() + "（点击切换）" }).
						OnClick(a.CycleThemeMode).
						Children(func() {
							ui.DynamicOn(func() ThemeMode { return a.themeMode.Get() }, func(mode ThemeMode) {
								switch mode {
								case ThemeLight:
									symbolIcon("sun.max", svgSun, 15, s.Color{})
								case ThemeDark:
									symbolIcon("moon", svgMoon, 15, s.Color{})
								default:
									symbolIcon("circle.lefthalf.filled", svgAuto, 15, s.Color{})
								}
							})
						})

					a.sideToolButton("命令面板 (⌘⇧P)", "command", svgCommand, a.OpenCommandPalette)
					a.sideToolButton("快捷键与说明", "questionmark.circle", svgInfo, func() { a.helpOpen.Set(true) })
				})
			})
		})
	})
}

func (a *App) navScopeButton(
	label, sfName string,
	fallback *ui.SVG,
	isActive func() bool,
	count func() int,
	activeWin ui.Reader[bool],
	onClick func(),
) {
	ui.Box().
		Style(s.Dynamic(func() s.Attr {
			if !isActive() {
				return stNavItem
			}
			if !activeWin.Get() {
				return stNavItemInactiveWin
			}
			return stNavItemActive
		})).
		Role(ui.RoleButton).Focusable().
		Label(label).
		OnClick(onClick).
		Children(func() {
			symbolIcon(sfName, fallback, 15, s.Color{})
			ui.Text(label).Style(s.Grow(1), s.SingleLine(true))
			ui.Text(func() string { return itoa(count()) }).Style(stCountBadge)
		})
}

func (a *App) sideToolButton(label, sfName string, fallback *ui.SVG, onClick func()) {
	ui.Box().Style(stIconBtn).
		Role(ui.RoleButton).Focusable().
		Label(label).Tooltip(label).
		OnClick(onClick).
		Children(func() {
			symbolIcon(sfName, fallback, 15, s.Color{})
		})
}
