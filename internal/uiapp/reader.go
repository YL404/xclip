package uiapp

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/YL404/xclip/internal/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/video"
)

var (
	stReaderBackdrop = s.Of(
		s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		s.Background(s.LightDark(s.RGBA(18, 22, 30, 0.46), s.RGBA(5, 7, 11, 0.72))),
		s.Align(s.Center), s.Justify(s.Center),
	)
	// 浅色依赖干净大阴影表达层级，深色依靠 1px 清晰轮廓与背景步进，避免边框与阴影双重堆叠。
	stReaderPanel = s.Of(
		s.Width(s.Percent(92)), s.Height(s.Percent(90)),
		s.MaxWidth(1380), s.MaxHeight(920),
		s.Background(s.Palette.Surface),
		s.Radius(12), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.Transparent, s.Palette.Border)),
		s.Shadow(s.BoxShadow{Y: 20, Blur: 54, Color: s.LightDark(s.RGBA(12, 16, 24, 0.24), s.RGBA(0, 0, 0, 0.42))}),
	)
	stReaderPanelExpanded = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Surface),
		s.Radius(0), s.Overflow(s.Clip),
	)
	stReaderTop = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Height(titleBarHeight), s.Padding(0, 16), s.NoShrink(true),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLineSubtle),
		s.Background(s.Palette.Surface),
	)
	stReaderTabGroup = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2),
		s.Padding(3), s.Radius(8), s.NoShrink(true),
		s.Background(colCanvasSubtle),
	)
	stReaderTab = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
		s.Height(26), s.Padding(0, 10), s.Radius(6),
		s.FontSize(12.5), s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.TextColor(s.Palette.Text)),
	)
	stReaderTabActive = s.Of(
		stReaderTab,
		s.Background(s.Palette.Surface),
		s.TextColor(s.Palette.Text),
		s.FontWeight(s.Semibold),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 2, Color: s.LightDark(s.RGBA(15, 20, 30, 0.08), s.RGBA(0, 0, 0, 0.24))}),
	)
	stIconBtnActive = s.Of(
		stIconBtn,
		s.Background(colAccentSoft),
		s.TextColor(s.Palette.Accent),
		s.Hover(s.Background(colAccentSoftHv), s.TextColor(s.Palette.Accent)),
	)
	stFileNavItem = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
		s.Width(s.Fill), s.Padding(7, 10), s.Radius(6),
		s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	stFileNavItemActive = s.Of(
		stFileNavItem,
		s.Background(colAccentSoft),
		s.TextColor(s.Palette.Accent),
		s.FontWeight(s.Medium),
	)
	stAssetRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
		s.Width(s.Fill), s.Padding(10, 12), s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	stMediaControls = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Padding(10, 14), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(colLineSubtle),
	)
	stInspectorSectionTitle = s.Of(
		s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted),
	)
)

func (a *App) readerOverlay(bar ui.Reader[ui.TitleBar]) {
	ui.DialogBase(a.readerOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(stReaderBackdrop)
		panel.Label("内容阅读").Style(s.Dynamic(func() s.Attr {
			if a.readerExpanded.Get() {
				return stReaderPanelExpanded
			}
			return stReaderPanel
		}))

		a.registerReaderShortcuts()

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			a.readerHeader(bar)
			ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Background(s.Palette.Background)).Children(func() {
				a.readerBody()
			})
		})
	})
}

func (a *App) registerReaderShortcuts() {
	inSubOverlay := func() bool {
		return a.lightboxOpen.Peek() || a.editTarget.Peek() != nil || a.deleteTarget.Peek() != nil
	}

	ui.Shortcut(0, ui.KeyLeft, func() {
		if inSubOverlay() || ui.Current().FocusTakesText() {
			return
		}
		a.NavigateReader(-1)
	})
	ui.Shortcut(0, ui.KeyRight, func() {
		if inSubOverlay() || ui.Current().FocusTakesText() {
			return
		}
		a.NavigateReader(1)
	})
	ui.Shortcut(ui.Cmd, ui.KeyI, func() {
		if inSubOverlay() {
			return
		}
		a.ToggleInspector()
	})
	ui.Shortcut(ui.Cmd, ui.KeyE, func() {
		if inSubOverlay() {
			return
		}
		if e := a.readerEntry.Peek(); e != nil {
			cp := *e
			a.editTarget.Set(&cp)
		}
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyC, func() {
		if inSubOverlay() {
			return
		}
		if e := a.readerEntry.Peek(); e != nil {
			a.CopyEntryID(e.ID)
		}
	})

	tabKeys := []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4}
	for i, key := range tabKeys {
		idx := i
		ui.Shortcut(ui.Cmd, key, func() {
			if inSubOverlay() {
				return
			}
			e := a.readerEntry.Peek()
			if e == nil {
				return
			}
			tabs := readerTabsFor(*e)
			if idx < len(tabs) {
				a.SelectReaderTab(tabs[idx].tab)
			}
		})
	}
}

func (a *App) readerHeader(bar ui.Reader[ui.TitleBar]) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		if !a.readerExpanded.Get() {
			return stReaderTop
		}
		tb := bar.Get()
		leftPad := float32(18)
		if tb.Left > 0 {
			leftPad = tb.Left + 12
		}
		rightPad := float32(18)
		if tb.Right > 0 {
			rightPad = tb.Right + 12
		}
		return s.Of(stReaderTop, s.Padding(0, rightPad, 0, leftPad))
	})).Children(func() {
		// 左侧：位置面包屑（点击“内容库”可关闭阅读器）+ 单行标题
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Grow(1)).Children(func() {
			ui.Box().
				Style(s.Padding(3, 6), s.Radius(5), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).
				Role(ui.RoleButton).Label("返回内容库").
				OnClick(a.CloseReader).
				Children(func() {
					ui.Text("内容库").Style(s.FontSize(12.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				})
			ui.Text("/").Style(s.FontSize(12), s.TextColor(s.Palette.BorderStrong))
			ui.Text(func() string {
				if e := a.readerEntry.Get(); e != nil {
					return e.Title
				}
				return ""
			}).Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Grow(1))
		})

		// 中间：单行整合的视图切换标签组（直接省去原先 44px 独立二级工具栏）
		ui.Show(func() bool { return a.readerEntry.Get() != nil && !a.readerLoading.Get() }, func() {
			ui.DynamicOn(func() string {
				e := a.readerEntry.Get()
				if e == nil {
					return ""
				}
				return e.ID + ":" + itoa(len(e.Assets))
			}, func(_ string) {
				entry := a.readerEntry.Peek()
				if entry == nil {
					return
				}
				tabs := readerTabsFor(*entry)
				codes := filterReadableAssets(entry.Assets, "code")
				hasVideo := hasAssetKind(entry.Assets, "video")

				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
					if len(tabs) > 1 {
						ui.Row().Style(stReaderTabGroup).Children(func() {
							for _, spec := range tabs {
								a.readerTabButton(spec.tab, spec.label, spec.count)
							}
						})
					}
					if hasVideo && len(codes) > 0 {
						ui.Box().
							Style(s.Dynamic(func() s.Attr {
								if a.readerCompare.Get() {
									return stSoftBtnActive
								}
								return stSoftBtn
							})).
							Role(ui.RoleButton).Focusable().
							Label("视频与代码并排对照").
							Tooltip("视频与代码并排对照").
							OnClick(func() {
								a.readerCompare.Set(!a.readerCompare.Peek())
								a.readerHitLine.Set(0)
							}).
							Children(func() {
								symbolIcon("rectangle.split.2x1", svgCompare, 13, s.Color{})
								ui.Text("对照")
							})
					}
				})
			})
		})

		// 右侧：队列导航 + 信息栏开关 + 编辑/删除/全屏/关闭
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.NoShrink(true)).Children(func() {
			queuePos := func() (idx, total int) {
				e := a.readerEntry.Get()
				if e == nil {
					return -1, 0
				}
				q := a.readerQueue.Get()
				return slices.Index(q, e.ID), len(q)
			}

			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Disabled(func() bool {
					idx, _ := queuePos()
					return idx <= 0
				}).
				Label("上一条内容").Tooltip("上一条 (←)").
				OnClick(func() { a.NavigateReader(-1) }).
				Children(func() { symbolIcon("chevron.left", svgLeft, 15, s.Color{}) })

			ui.Show(func() bool {
				idx, total := queuePos()
				return idx >= 0 && total > 1
			}, func() {
				ui.Text(func() string {
					idx, total := queuePos()
					return fmt.Sprintf("%d/%d", idx+1, total)
				}).Style(s.Of(stTinyLabel, stTabular, s.Padding(0, 2)))
			})

			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Disabled(func() bool {
					idx, total := queuePos()
					return idx < 0 || idx >= total-1
				}).
				Label("下一条内容").Tooltip("下一条 (→)").
				OnClick(func() { a.NavigateReader(1) }).
				Children(func() { symbolIcon("chevron.right", svgRight, 15, s.Color{}) })

			ui.Box().Style(s.Width(1), s.Height(16), s.Background(colLineSubtle), s.Margin(0, 4))

			ui.Box().
				Style(s.Dynamic(func() s.Attr {
					if a.inspectorOpen.Get() && !a.readerCompare.Get() {
						return stIconBtnActive
					}
					return stIconBtn
				})).
				Role(ui.RoleButton).Focusable().
				Label("显示或隐藏信息栏").Tooltip("信息侧栏 (⌘I)").
				OnClick(a.ToggleInspector).
				Children(func() { symbolIcon("sidebar.right", svgInspector, 15, s.Color{}) })

			ui.Box().Style(stSoftBtn).Role(ui.RoleButton).Focusable().
				Label("编辑内容").Tooltip("编辑内容 (⌘E)").
				OnClick(func() {
					if e := a.readerEntry.Peek(); e != nil {
						cp := *e
						a.editTarget.Set(&cp)
					}
				}).
				Children(func() {
					symbolIcon("pencil", svgEdit, 13, s.Color{})
					ui.Text("编辑")
				})

			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Label("删除条目").Tooltip("删除条目").
				OnClick(func() {
					if e := a.readerEntry.Peek(); e != nil {
						a.RequestDeleteEntry(*e)
					}
				}).
				Children(func() { symbolIcon("trash", svgTrash, 14, s.Palette.Danger) })

			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Label("切换全屏阅读").Tooltip("展开 / 还原阅读窗口").
				OnClick(func() { a.readerExpanded.Set(!a.readerExpanded.Peek()) }).
				Children(func() { symbolIcon("arrow.up.left.and.arrow.down.right", svgExpand, 14, s.Color{}) })

			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Label("关闭阅读").Tooltip("关闭 (Esc)").
				OnClick(a.CloseReader).
				Children(func() { symbolIcon("xmark", svgClose, 15, s.Color{}) })
		})
	})
}

func (a *App) readerTabButton(tab ReaderTab, label string, count int) {
	ui.Box().
		Style(s.Dynamic(func() s.Attr {
			if a.readerTab.Get() == tab && !a.readerCompare.Get() {
				return stReaderTabActive
			}
			return stReaderTab
		})).
		Role(ui.RoleButton).Focusable().
		Label(label).
		OnClick(func() { a.SelectReaderTab(tab) }).
		Children(func() {
			ui.Text(label)
			if count > 0 {
				ui.Text(itoa(count)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), stTabular)
			}
		})
}

type readerViewKey struct {
	loading bool
	err     string
	entryID string
	assetID string
	tab     ReaderTab
	compare bool
}

func (a *App) readerBody() {
	inspectorW := ui.NewSignal[float32](312)

	keyFn := func() readerViewKey {
		entry := a.readerEntry.Get()
		eid := ""
		if entry != nil {
			eid = entry.ID
		}
		return readerViewKey{
			loading: a.readerLoading.Get(),
			err:     a.readerErr.Get(),
			entryID: eid,
			assetID: a.readerAssetID.Get(),
			tab:     a.readerTab.Get(),
			compare: a.readerCompare.Get(),
		}
	}

	ui.DynamicOn(keyFn, func(k readerViewKey) {
		if k.loading {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
				ui.Spinner()
				ui.Text("正在读取内容…").Style(stMutedLabel)
			})
			return
		}
		if k.err != "" {
			ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(32)).Children(func() {
				ui.Text("读取条目失败").Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger))
				ui.Text(k.err).Style(stMutedLabel)
			})
			return
		}
		entry := a.readerEntry.Peek()
		if entry == nil {
			return
		}

		docs := filterReadableAssets(entry.Assets, "text")
		codes := filterReadableAssets(entry.Assets, "code")
		var firstVideo *core.Asset
		for i := range entry.Assets {
			if entry.Assets[i].Kind == "video" {
				firstVideo = &entry.Assets[i]
				break
			}
		}

		if k.compare && firstVideo != nil && len(codes) > 0 {
			codeAsset := findAsset(codes, k.assetID)
			if codeAsset == nil {
				codeAsset = &codes[0]
			}
			a.readerComparePane(*entry, *firstVideo, *codeAsset, codes)
			return
		}

		// 解析当前聚焦的附件，供主画布与右侧信息栏共享上下文
		activeAsset := findAsset(entry.Assets, k.assetID)
		renderPrimary := func() {
			switch k.tab {
			case TabCode:
				if len(codes) > 0 {
					codeAsset := findAsset(codes, k.assetID)
					if codeAsset == nil {
						codeAsset = &codes[0]
					}
					a.readerCodePane(*entry, *codeAsset, codes)
					return
				}
			case TabDocument:
				if len(docs) > 0 {
					docAsset := findAsset(docs, k.assetID)
					if docAsset == nil {
						docAsset = documentAsset(entry.Assets)
					}
					if docAsset == nil {
						docAsset = &docs[0]
					}
					a.readerDocumentPane(*entry, *docAsset, docs)
					return
				}
			case TabOverview:
				asset := activeAsset
				if asset == nil || !isMediaKind(asset.Kind) {
					for i := range entry.Assets {
						if isMediaKind(entry.Assets[i].Kind) {
							asset = &entry.Assets[i]
							break
						}
					}
				}
				if asset != nil && isMediaKind(asset.Kind) {
					a.readerMediaPane(*entry, *asset)
					return
				}
				if asset != nil {
					a.readerUnsupportedPane(*entry, *asset)
					return
				}
			}
			a.readerFilesPane(*entry)
		}

		// 主画布 + 统一可拖拽、可一键收起的右侧 Inspector 信息栏
		ui.Split(inspectorW, renderPrimary, func() {
			a.readerInspectorPane(*entry, activeAsset)
		}).
			Second().
			Reset(312).
			Limits(ui.SplitLimits{FirstMin: 420, SecondMin: 260, SecondMax: 420}).
			Collapsed(func() bool { return !a.inspectorOpen.Get() }).
			Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (a *App) readerInspectorPane(entry core.Entry, activeAsset *core.Asset) {
	if activeAsset == nil {
		activeAsset = primaryAsset(entry.Assets)
	}
	ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Background(colCanvasSubtle)).Children(func() {
		ui.Column().Style(s.Padding(20, 20, 32, 20), s.Gap(16)).Children(func() {
			// 短码 + 来源 + 收录日期
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				ui.Box().Style(s.Of(stMiniTag, s.Font("monospace"))).
					Role(ui.RoleButton).Label("复制内容编码 #" + shortID(entry.ID)).
					Tooltip("点击复制编码 (⌘⇧C)").
					OnClick(func() { a.CopyEntryID(entry.ID) }).
					Children(func() { ui.Text("#" + shortID(entry.ID)) })
				ui.Text(sourceLabel(entry.Source)).Style(stTinyLabel)
				ui.Text(relativeDate(entry.CreatedAt)).Style(s.Of(stTinyLabel, stTabular))
			})

			// 完整标题（便于在媒体/代码/长标题截断时随时查阅）
			ui.Text(entry.Title).Style(
				s.FontSize(15.5), s.FontWeight(s.Semibold), s.LineHeight(1.45),
				s.TextColor(s.Palette.Text),
			)

			// 个人备注
			if strings.TrimSpace(entry.Note) != "" {
				ui.Column().Style(
					s.Gap(5), s.Padding(11, 13), s.Radius(8),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colLineSubtle),
				).Children(func() {
					ui.Text("个人备注").Style(stInspectorSectionTitle)
					ui.Text(entry.Note).Style(s.FontSize(13), s.LineHeight(1.68), s.TextColor(s.Palette.Text))
				})
			}

			// 英文摘要（无摘要时温和提示并可一键去编辑）
			ui.Column().Style(s.Gap(5)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
					ui.Text("英文摘要").Style(stInspectorSectionTitle)
					if strings.TrimSpace(entry.Summary) == "" {
						ui.Box().Style(stSideToggleLink).Role(ui.RoleButton).Focusable().
							OnClick(func() {
								cp := entry
								a.editTarget.Set(&cp)
							}).
							Children(func() { ui.Text("补充") })
					}
				})
				if strings.TrimSpace(entry.Summary) != "" {
					ui.Text(entry.Summary).Style(s.FontSize(13), s.LineHeight(1.62), s.TextColor(s.Palette.TextMuted))
				} else {
					ui.Row().Style(
						s.Align(s.Center), s.Gap(7), s.Padding(8, 10), s.Radius(7),
						s.Background(colWarningBg),
					).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(colPendingDot), s.NoShrink(true))
						ui.Text("待提炼，尚无英文摘要").Style(s.FontSize(12), s.TextColor(colWarningText))
					})
				}
			})

			// 标签
			ui.Column().Style(s.Gap(7)).Children(func() {
				ui.Text("标签").Style(stInspectorSectionTitle)
				if len(entry.Tags) > 0 {
					ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
						for _, slug := range entry.Tags {
							sl := slug
							ui.Box().Style(s.Of(stMiniTag, s.Height(24), s.Padding(0, 8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colLineSubtle))).
								Role(ui.RoleButton).
								Tooltip("点击按此标签筛选").
								OnClick(func() {
									a.CloseReader()
									a.ToggleTag(sl)
								}).
								Children(func() { ui.Text(func() string { return a.tagName(sl) }) })
						}
					})
				} else {
					ui.Text("未添加标签").Style(stTinyLabel)
				}
			})

			// 同条目附件清单（多文件时提供直达跳转）
			if len(entry.Assets) > 1 {
				ui.Column().Style(s.Gap(4), s.PaddingTop(12), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colLineSubtle)).Children(func() {
					ui.Text(fmt.Sprintf("包含文件 (%d)", len(entry.Assets))).Style(s.Of(stInspectorSectionTitle, stTabular, s.MarginBottom(4)))
					limit := min(len(entry.Assets), 10)
					for i := 0; i < limit; i++ {
						item := entry.Assets[i]
						sf, fb := assetSymbolName(item.Kind)
						st := stFileNavItem
						if activeAsset != nil && item.ID == activeAsset.ID {
							st = stFileNavItemActive
						}
						ui.Row().Style(st).
							Role(ui.RoleButton).Focusable().
							Tooltip(item.Path).
							OnClick(func() { a.SelectReaderAsset(item.ID) }).
							Children(func() {
								symbolIcon(sf, fb, 13, s.Color{})
								ui.Text(item.Path).Style(s.Font("monospace"), s.FontSize(11.5), s.SingleLine(true), s.Grow(1))
								ui.Text(formatBytes(item.Size)).Style(s.Of(stTinyLabel, stTabular))
							})
					}
					if len(entry.Assets) > limit {
						ui.Box().Style(stSideToggleLink).Role(ui.RoleButton).Focusable().
							OnClick(func() { a.SelectReaderTab(TabFiles) }).
							Children(func() {
								ui.Text(fmt.Sprintf("查看全部 %d 个文件", len(entry.Assets))).Style(stTabular)
							})
					}
				})
			}

			// 当前附件操作（2×2 整齐双列布局，避免末行孤儿按钮）
			if activeAsset != nil {
				ui.Column().Style(s.Gap(8), s.PaddingTop(12), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colLineSubtle)).Children(func() {
					ui.Text("当前文件操作").Style(stInspectorSectionTitle)
					a.assetActionGrid(entry, *activeAsset)
				})
			}

			ui.Column().Style(s.Gap(7), s.PaddingTop(12), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colLineSubtle)).Children(func() {
				ui.Text("收录信息").Style(stInspectorSectionTitle)
				metaRow("来源", entry.Source, "本地收录")
				metaRow("收录时间", entry.CreatedAt.In(time.Local).Format("2006-01-02 15:04"), "")
				var totalBytes int64
				for _, it := range entry.Assets {
					totalBytes += it.Size
				}
				metaRow("文件规模", fmt.Sprintf("%d 个文件，共 %s", len(entry.Assets), formatBytes(totalBytes)), "")
			})
		})
	})
}

func (a *App) readerMediaPane(entry core.Entry, asset core.Asset) {
	ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(920), s.Margin(0, s.AutoMargin), s.Padding(24, 28, 36, 28), s.Gap(16)).Children(func() {
			a.mediaStage(entry, asset)
		})
	})
}

func (a *App) mediaStage(entry core.Entry, asset core.Asset) {
	uiCtx := ui.Current()
	switch asset.Kind {
	case "image":
		imgSig := a.media.Image(asset, 2048, uiCtx)
		images := make([]core.Asset, 0)
		for _, item := range entry.Assets {
			if item.Kind == "image" {
				images = append(images, item)
			}
		}

		ui.ZStack().
			Style(s.Width(s.Fill), s.Height(500), s.Radius(10), s.Overflow(s.Clip), s.Background(colCoverBg), s.BorderWidth(1), s.BorderColor(colMediaInset), s.Cursor(s.CursorZoomIn)).
			Role(ui.RoleButton).Label("点击放大图片").
			OnClick(func() {
				idx := 0
				for i, item := range images {
					if item.ID == asset.ID {
						idx = i
						break
					}
				}
				a.lightboxIndex.Set(idx)
				a.lightboxOpen.Set(true)
			}).
			Children(func() {
				ui.Show(func() bool { return imgSig.Get() != nil }, func() {
					ui.Image(imgSig).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Spinner()
					})
				})
				ui.Box().Style(s.Of(stOverlayBadge, s.Position(s.Absolute), s.Right(10), s.Bottom(10))).Children(func() {
					ui.Text("点击查看大图")
				})
			})

		if len(images) > 1 {
			ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
				for _, item := range images {
					it := item
					thumbSig := a.media.Image(it, 240, uiCtx)
					active := it.ID == asset.ID
					borderCol := s.Palette.Border
					if active {
						borderCol = s.Palette.Accent
					}
					ui.Box().
						Style(s.Width(72), s.Height(50), s.Radius(6), s.Overflow(s.Clip), s.Background(colCoverBg), s.BorderWidth(2), s.BorderColor(borderCol), s.Cursor(s.CursorPointer)).
						Role(ui.RoleButton).Label("切换图片 " + it.Path).
						OnClick(func() { a.SelectReaderAsset(it.ID) }).
						Children(func() {
							ui.Show(func() bool { return thumbSig.Get() != nil }, func() {
								ui.Image(thumbSig).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
							})
						})
				}
			})
		}

		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(asset.Path).Style(s.Of(stTinyLabel, s.Font("monospace"), s.SingleLine(true)))
			ui.Text(formatBytes(asset.Size)).Style(s.Of(stTinyLabel, stTabular))
		})

	case "video", "audio":
		a.nativeMediaPlayer(asset)
	}
}

// nativeMediaPlayer 使用 MyGo 原生 ui/video（macOS AVFoundation GPU 硬件解码）播放视频与音频。
func (a *App) nativeMediaPlayer(asset core.Asset) {
	uiCtx := ui.Current()
	playerSig := ui.NewSignal[*ui.VideoPlayer](nil)
	errSig := ui.NewSignal("")
	seekSig := ui.NewSignal(0.0)
	rateIdx := ui.NewSignal(0)
	rates := []float64{1.0, 1.5, 2.0}
	rateLabels := []string{"1.0x", "1.5x", "2.0x"}

	autoplay := a.readerAutoplay.Peek()
	savedPos := a.PlaybackProgress(asset.ID)
	syncingSlider := false
	closed := false

	go func() {
		mediaPath, err := a.rt.ReadOnlyAssetCopy(context.Background(), asset.ID)
		if err != nil {
			postUI(uiCtx, func() {
				if !closed {
					errSig.Set(err.Error())
				}
			})
			return
		}
		p, err := video.Open(mediaPath)
		postUI(uiCtx, func() {
			if autoplay {
				a.readerAutoplay.Set(false)
			}
			if closed {
				if p != nil {
					p.Close()
				}
				return
			}
			if err != nil {
				errSig.Set("此格式暂无法在应用内播放，可通过“快速查看”或“在访达中显示”打开。")
				return
			}
			if !autoplay {
				p.Pause()
			}
			if savedPos > 1 {
				p.Seek(time.Duration(savedPos * float64(time.Second)))
			}
			playerSig.Set(p)
		})
	}()

	ui.OnCleanup(func() {
		closed = true
		if p := playerSig.Peek(); p != nil {
			a.SavePlaybackProgress(asset.ID, p.Position().Seconds(), p.Ended())
			p.Pause()
			p.Close()
			playerSig.Set(nil)
		}
	})

	// 同步播放位置到进度滑块，并定时持久化进度
	type playbackSnap struct {
		pos   float64
		dur   float64
		ended bool
	}
	lastSaved := savedPos
	ui.Watch(func() playbackSnap {
		p := playerSig.Get()
		if p == nil {
			return playbackSnap{}
		}
		return playbackSnap{
			pos:   p.Position().Seconds(),
			dur:   p.Duration().Seconds(),
			ended: p.Ended(),
		}
	}, func(cur, _ playbackSnap) {
		if cur.dur > 0 {
			syncingSlider = true
			seekSig.Set(cur.pos / cur.dur)
			syncingSlider = false
		}
		if cur.ended {
			a.SavePlaybackProgress(asset.ID, 0, true)
			lastSaved = 0
		} else if cur.pos-lastSaved > 3 || lastSaved-cur.pos > 3 {
			a.SavePlaybackProgress(asset.ID, cur.pos, false)
			lastSaved = cur.pos
		}
	})

	ui.Watch(func() float64 { return seekSig.Get() }, func(v, _ float64) {
		if syncingSlider {
			return
		}
		if p := playerSig.Peek(); p != nil {
			if dur := p.Duration(); dur > 0 {
				p.Seek(time.Duration(v * float64(dur)))
			}
		}
	})

	ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
		if asset.Kind == "video" {
			ui.Box().Style(s.Width(s.Fill), s.Height(480), s.Radius(10), s.Overflow(s.Clip), s.Background(colCodeBg), s.BorderWidth(1), s.BorderColor(colMediaInset)).Children(func() {
				ui.Dynamic(func() {
					if msg := errSig.Get(); msg != "" {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
							ui.Text(msg).Style(s.FontSize(13), s.TextColor(colCodeMuted), s.TextAlign(s.Center))
						})
						return
					}
					p := playerSig.Get()
					if p == nil {
						ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
							ui.Spinner()
							ui.Text("正在准备硬件解码…").Style(s.FontSize(12), s.TextColor(colCodeMuted))
						})
						return
					}
					ui.Video(p).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			})
		} else {
			ui.Row().Style(s.Width(s.Fill), s.Padding(20, 22), s.Radius(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(colLineSubtle), s.Align(s.Center), s.Gap(14)).Children(func() {
				symbolIcon("waveform", svgAudio, 28, s.Palette.Accent)
				ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
					name, _ := pathParts(asset.Path)
					ui.Text(name).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
					ui.Text(fmt.Sprintf("音频原件 · %s", formatBytes(asset.Size))).Style(s.Of(stTinyLabel, stTabular))
				})
			})
		}

		// 原生播放控制条
		ui.Show(func() bool { return playerSig.Get() != nil }, func() {
			ui.Row().Style(stMediaControls).Children(func() {
				ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
					Label("播放或暂停").
					OnClick(func() {
						p := playerSig.Peek()
						if p == nil {
							return
						}
						if p.Playing() {
							p.Pause()
						} else {
							if p.Ended() {
								p.Seek(0)
							}
							p.Play()
						}
					}).
					Children(func() {
						ui.DynamicOn(func() bool {
							p := playerSig.Get()
							return p != nil && p.Playing()
						}, func(playing bool) {
							if playing {
								symbolIcon("pause.fill", svgPause, 14, s.Palette.Text)
							} else {
								symbolIcon("play.fill", svgPlay, 14, s.Palette.Text)
							}
						})
					})

				ui.Text(func() string {
					p := playerSig.Get()
					if p == nil {
						return "0:00"
					}
					return formatDuration(p.Position().Seconds())
				}).Style(s.Of(s.FontSize(12), s.Font("monospace"), stTabular, s.TextColor(s.Palette.TextMuted), s.Width(42)))

				ui.Slider(seekSig, 0, 1).Label("播放进度").Style(s.Grow(1))

				ui.Text(func() string {
					p := playerSig.Get()
					if p == nil {
						return "0:00"
					}
					return formatDuration(p.Duration().Seconds())
				}).Style(s.Of(s.FontSize(12), s.Font("monospace"), stTabular, s.TextColor(s.Palette.TextMuted), s.Width(42), s.TextAlign(s.End)))

				ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
					Label("静音切换").Tooltip("静音 / 取消静音").
					OnClick(func() {
						if p := playerSig.Peek(); p != nil {
							p.SetMuted(!p.Muted())
						}
					}).
					Children(func() {
						ui.DynamicOn(func() bool {
							p := playerSig.Get()
							return p != nil && p.Muted()
						}, func(muted bool) {
							if muted {
								symbolIcon("speaker.slash", svgMuted, 14, s.Palette.TextMuted)
							} else {
								symbolIcon("speaker.wave.2", svgSpeaker, 14, s.Palette.Text)
							}
						})
					})

				ui.Box().Style(s.Of(stSoftBtn, s.Height(26), s.Padding(0, 8), s.FontSize(11.5), stTabular)).
					Role(ui.RoleButton).Focusable().
					Label("切换倍速").Tooltip("点击切换播放倍速").
					OnClick(func() {
						next := (rateIdx.Peek() + 1) % len(rates)
						rateIdx.Set(next)
						if p := playerSig.Peek(); p != nil {
							p.SetRate(rates[next])
						}
					}).
					Children(func() {
						ui.Text(func() string { return rateLabels[rateIdx.Get()] })
					})

				if asset.Kind == "video" {
					ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
						Label("画中画").Tooltip("画中画模式").
						OnClick(func() {
							if p := playerSig.Peek(); p != nil {
								p.TogglePictureInPicture()
							}
						}).
						Children(func() { symbolIcon("pip", svgPiP, 14, s.Palette.Text) })
				}
			})
		})

		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(asset.Path).Style(s.Of(stTinyLabel, s.Font("monospace"), s.SingleLine(true)))
			ui.Text(formatBytes(asset.Size)).Style(s.Of(stTinyLabel, stTabular))
		})
	})
}

func (a *App) readerDocumentPane(entry core.Entry, asset core.Asset, docs []core.Asset) {
	uiCtx := ui.Current()
	txtSig := a.media.Text(entry.ID, asset, uiCtx)
	isMD := strings.HasSuffix(strings.ToLower(asset.Path), ".md")

	renderDoc := func() {
		ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Surface)).Children(func() {
			// Read 模式：65–72ch 舒适阅读栏宽，15 DIP 正文 + 1.75 行高；元数据已统一归入右侧 Inspector。
			ui.Column().Style(s.Width(s.Fill), s.MaxWidth(740), s.Margin(0, s.AutoMargin), s.Padding(26, 36, 56, 36), s.Gap(16)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0), s.Grow(1)).Children(func() {
						symbolIcon("doc.text", svgDoc, 13, s.Palette.TextMuted)
						ui.Text(asset.Path).Style(s.Of(stTinyLabel, s.Font("monospace"), s.SingleLine(true)))
						ui.Show(func() bool { return a.readerHitLine.Get() > 0 }, func() {
							ui.Text(func() string { return fmt.Sprintf("命中第 %d 行", a.readerHitLine.Get()) }).Style(stMatchBadge)
						})
					})
					ui.Box().Style(s.Of(stSoftBtn, s.Height(28), s.Padding(0, 9))).Role(ui.RoleButton).Focusable().
						OnClick(func() { a.CopyText(txtSig.Peek(), "文档全文") }).
						Children(func() {
							symbolIcon("doc.on.doc", svgCopy, 12, s.Color{})
							ui.Text("复制全文")
						})
				})

				ui.Text(entry.Title).Style(
					s.FontSize(23), s.FontWeight(s.Semibold), s.LineHeight(1.38),
					s.TextColor(s.Palette.Text),
					s.PaddingBottom(12), s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLineSubtle),
				)

				if isMD {
					mdOpts := &markdown.Options{
						Theme: &markdown.Theme{
							FontSize:       15,
							LineHeight:     1.75,
							CodeLineHeight: 1.55,
							BlockSpacing:   0.95,
							LinkUnderline:  true,
						},
						WrapCode: true,
						LoadImage: func(rawURL string) (ui.ImageSource, error) {
							return a.media.LoadSyncImage(entry, asset.Path, rawURL)
						},
						OnLink: func(dest string) bool {
							if target := resolveEntryAsset(dest, asset.Path, entry.Assets); target != nil {
								a.SelectReaderAsset(target.ID)
								return true
							}
							return false
						},
					}
					markdown.View(func() string {
						raw := txtSig.Get()
						if raw == "" {
							return ""
						}
						return stripLeadingH1(raw)
					}, mdOpts).Style(s.Width(s.Fill))
				} else {
					ui.Text(txtSig).Style(s.Font("monospace"), s.FontSize(13), s.LineHeight(1.75), s.TextColor(s.Palette.Text))
				}
			})
		})
	}

	if len(docs) <= 1 {
		renderDoc()
		return
	}

	navW := ui.NewSignal[float32](200)
	ui.Split(navW, func() {
		a.assetFileSidebar("文档文件", docs, asset.ID, "doc.text", svgDoc)
	}, renderDoc).
		Limits(ui.SplitLimits{FirstMin: 160, FirstMax: 280}).
		Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) readerCodePane(entry core.Entry, asset core.Asset, codes []core.Asset) {
	if len(codes) <= 1 {
		a.codeEditorPane(entry, asset, nil)
		return
	}
	navW := ui.NewSignal[float32](210)
	ui.Split(navW, func() {
		a.assetFileSidebar("代码文件", codes, asset.ID, "chevron.left.forwardslash.chevron.right", svgCode)
	}, func() {
		a.codeEditorPane(entry, asset, nil)
	}).
		Limits(ui.SplitLimits{FirstMin: 160, FirstMax: 300}).
		Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) readerComparePane(entry core.Entry, videoAsset, codeAsset core.Asset, codes []core.Asset) {
	splitPct := ui.NewSignal[float32](48)
	ui.SplitPercent(splitPct, func() {
		ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Background)).Children(func() {
			ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
				ui.Text(entry.Title).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				a.mediaStage(entry, videoAsset)
				if intro := entry.Note; intro != "" {
					ui.Text(intro).Style(s.FontSize(13), s.LineHeight(1.65), s.TextColor(s.Palette.TextMuted))
				} else if entry.Summary != "" {
					ui.Text(entry.Summary).Style(s.FontSize(13), s.LineHeight(1.65), s.TextColor(s.Palette.TextMuted))
				}
			})
		})
	}, func() {
		a.codeEditorPane(entry, codeAsset, codes)
	}).Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill))
}

// codeEditorPane 使用 MyGo 原生 ui/editor（Zed 风格虚拟化高亮代码视图）展示代码文件。
func (a *App) codeEditorPane(entry core.Entry, asset core.Asset, switchable []core.Asset) {
	uiCtx := ui.Current()
	txtSig := a.media.Text(entry.ID, asset, uiCtx)
	buf := editor.NewBuffer(txtSig.Peek())
	if lang := editor.LanguageFor(asset.Path); lang != nil {
		buf.SetLanguage(lang)
	}
	edState := &editor.State{
		Buffer:          buf,
		ReadOnly:        true,
		NoScrollPastEnd: true,
		NoStickyScroll:  true,
	}

	applied := txtSig.Peek() != ""
	hitLine := a.readerHitLine.Peek()
	searchQuery := a.query.Peek()

	applySearchAndLine := func() {
		if searchQuery != "" {
			edState.Find(searchQuery)
		}
		if hitLine > 0 {
			edState.ScrollTo(hitLine - 1)
		}
		edState.Refresh()
	}
	if applied {
		applySearchAndLine()
	}

	ui.Watch(func() string { return txtSig.Get() }, func(content, _ string) {
		if content == "" && applied {
			return
		}
		newBuf := editor.NewBuffer(content)
		if lang := editor.LanguageFor(asset.Path); lang != nil {
			newBuf.SetLanguage(lang)
		}
		edState.Buffer = newBuf
		applied = true
		applySearchAndLine()
	})

	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
		// 紧凑代码路径条：浅沉底色区分代码正文，去掉冗余高度
		ui.Row().Style(
			s.Align(s.Center), s.Gap(8), s.Height(38), s.Padding(0, 14), s.NoShrink(true),
			s.Background(colPaperBg), s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLineSubtle),
		).Children(func() {
			if len(switchable) > 1 {
				selID := ui.NewSignal(asset.ID)
				ids := make([]string, len(switchable))
				pathMap := make(map[string]string, len(switchable))
				for i, c := range switchable {
					ids[i] = c.ID
					pathMap[c.ID] = c.Path
				}
				ui.Watch(func() string { return selID.Get() }, func(next, prev string) {
					if next != "" && next != prev {
						a.SelectReaderAsset(next)
					}
				})
				ui.SelectNamed(selID, ids, func(id string) string { return pathMap[id] }).
					Label("切换代码文件").Style(s.MaxWidth(320))
				ui.Spacer()
			} else {
				symbolIcon("chevron.left.forwardslash.chevron.right", svgCode, 12, s.Palette.TextMuted)
				ui.Text(asset.Path).Style(s.Font("monospace"), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1))
			}

			ui.Box().Style(s.Of(stSoftBtn, s.Height(26), s.Padding(0, 9), s.FontSize(12))).Role(ui.RoleButton).Focusable().
				OnClick(func() { a.CopyText(txtSig.Peek(), "代码全文") }).
				Children(func() {
					symbolIcon("doc.on.doc", svgCopy, 12, s.Color{})
					ui.Text("复制代码")
				})
			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Label("快速查看").Tooltip("快速查看").
				OnClick(func() { a.QuickLookAsset(asset.ID) }).
				Children(func() { symbolIcon("eye", svgEye, 14, s.Color{}) })
			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Focusable().
				Label("在访达中显示").Tooltip("在访达中显示").
				OnClick(func() { a.RevealAsset(asset.ID) }).
				Children(func() { symbolIcon("folder", svgFolder, 14, s.Color{}) })
		})

		editor.View(edState).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	})
}

func (a *App) assetFileSidebar(title string, assets []core.Asset, activeID, sfName string, fallback *ui.SVG) {
	ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Background(colCanvasSubtle)).Children(func() {
		ui.Text(fmt.Sprintf("%s (%d)", title, len(assets))).
			Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Padding(14, 12, 8, 12), stTabular)
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Padding(0, 8, 12, 8), s.Gap(2)).Children(func() {
				for _, item := range assets {
					it := item
					name, dir := pathParts(it.Path)
					st := stFileNavItem
					if it.ID == activeID {
						st = stFileNavItemActive
					}
					ui.Box().Style(st).Role(ui.RoleButton).Focusable().
						Tooltip(it.Path).
						OnClick(func() { a.SelectReaderAsset(it.ID) }).
						Children(func() {
							symbolIcon(sfName, fallback, 13, s.Color{})
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Text(name).Style(s.Font("monospace"), s.FontSize(12), s.SingleLine(true))
								if dir != "" {
									ui.Text(dir).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								}
							})
						})
				}
			})
		})
	})
}

func (a *App) readerFilesPane(entry core.Entry) {
	ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.Palette.Surface)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(780), s.Margin(0, s.AutoMargin), s.Padding(26, 32, 48, 32), s.Gap(4)).Children(func() {
			ui.Text("全部文件").Style(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Text(fmt.Sprintf("共 %d 个文件，可直接拖出到访达或其他应用", len(entry.Assets))).
				Style(s.Of(stMutedLabel, stTabular, s.MarginBottom(12)))

			for _, item := range entry.Assets {
				it := item
				sf, fb := assetSymbolName(it.Kind)
				row := ui.Row().Style(stAssetRow).
					Role(ui.RoleButton).Focusable().
					OnClick(func() { a.SelectReaderAsset(it.ID) }).
					ContextMenu(func(m *ui.Menu) {
						m.Item("预览文件").OnClick(func() { a.SelectReaderAsset(it.ID) })
						m.Item("快速查看").OnClick(func() { a.QuickLookAsset(it.ID) })
						m.Item("在访达中显示").OnClick(func() { a.RevealAsset(it.ID) })
						m.Item("分享…").OnClick(func() { a.ShareAsset(it.ID, it.Path) })
						m.Separator()
						m.Item("复制本地路径").OnClick(func() { a.CopyText(it.LocalPath, "附件路径") })
					})
				if dragData, ok := a.AssetDragData(it); ok {
					row.DragData(dragData).DragStartDistance(8)
				}
				row.Children(func() {
					symbolIcon(sf, fb, 18, s.Palette.TextMuted)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(it.Path).Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
						ui.Text(fmt.Sprintf("%s · %s", kindLabel(it.Kind), formatBytes(it.Size))).Style(s.Of(stTinyLabel, stTabular))
					})
					ui.Box().Style(stIconBtn).Role(ui.RoleButton).Tooltip("快速查看").
						OnClick(func() { a.QuickLookAsset(it.ID) }).
						Children(func() { symbolIcon("eye", svgEye, 14, s.Color{}) })
					ui.Box().Style(stIconBtn).Role(ui.RoleButton).Tooltip("在访达中显示").
						OnClick(func() { a.RevealAsset(it.ID) }).
						Children(func() { symbolIcon("folder", svgFolder, 14, s.Color{}) })
					ui.Box().Style(stIconBtn).Role(ui.RoleButton).Tooltip("分享").
						OnClick(func() { a.ShareAsset(it.ID, it.Path) }).
						Children(func() { symbolIcon("square.and.arrow.up", svgShare, 14, s.Color{}) })
				})
			}
		})
	})
}

func (a *App) readerUnsupportedPane(entry core.Entry, asset core.Asset) {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(36)).Children(func() {
		symbolIcon("doc", svgDoc, 32, s.Palette.TextMuted)
		ui.Text(asset.Path).Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text(fmt.Sprintf("%s · %s · 原始文件已保存在本地库，可使用快速查看或在访达中打开。", kindLabel(asset.Kind), formatBytes(asset.Size))).
			Style(s.Of(stMutedLabel, stTabular, s.TextAlign(s.Center)))
		ui.Row().Style(s.Gap(8), s.MarginTop(6)).Children(func() {
			a.assetActionButtons(entry, asset)
		})
	})
}

func (a *App) assetActionGrid(entry core.Entry, asset core.Asset) {
	btnStyle := s.Of(stSoftBtn, s.Height(29), s.Padding(0, 8), s.FontSize(12), s.Grow(1), s.MinWidth(0))
	ui.Column().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(btnStyle).Role(ui.RoleButton).Focusable().
				OnClick(func() { a.QuickLookAsset(asset.ID) }).
				Children(func() {
					symbolIcon("eye", svgEye, 12, s.Color{})
					ui.Text("快速查看")
				})
			ui.Box().Style(btnStyle).Role(ui.RoleButton).Focusable().
				OnClick(func() { a.RevealAsset(asset.ID) }).
				Children(func() {
					symbolIcon("folder", svgFolder, 12, s.Color{})
					ui.Text("访达显示")
				})
		})
		ui.Row().Style(s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(btnStyle).Role(ui.RoleButton).Focusable().
				OnClick(func() { a.ShareAsset(asset.ID, entry.Title) }).
				Children(func() {
					symbolIcon("square.and.arrow.up", svgShare, 12, s.Color{})
					ui.Text("分享")
				})
			ui.Box().Style(btnStyle).Role(ui.RoleButton).Focusable().
				OnClick(func() { a.CopyText(asset.LocalPath, "附件路径") }).
				Children(func() {
					symbolIcon("doc.on.doc", svgCopy, 12, s.Color{})
					ui.Text("复制路径")
				})
		})
	})
}

func (a *App) assetActionButtons(entry core.Entry, asset core.Asset) {
	ui.Box().Style(s.Of(stSoftBtn, s.Height(28), s.Padding(0, 9), s.FontSize(12))).Role(ui.RoleButton).Focusable().
		OnClick(func() { a.QuickLookAsset(asset.ID) }).
		Children(func() {
			symbolIcon("eye", svgEye, 12, s.Color{})
			ui.Text("快速查看")
		})
	ui.Box().Style(s.Of(stSoftBtn, s.Height(28), s.Padding(0, 9), s.FontSize(12))).Role(ui.RoleButton).Focusable().
		OnClick(func() { a.RevealAsset(asset.ID) }).
		Children(func() {
			symbolIcon("folder", svgFolder, 12, s.Color{})
			ui.Text("访达显示")
		})
	ui.Box().Style(s.Of(stSoftBtn, s.Height(28), s.Padding(0, 9), s.FontSize(12))).Role(ui.RoleButton).Focusable().
		OnClick(func() { a.ShareAsset(asset.ID, entry.Title) }).
		Children(func() {
			symbolIcon("square.and.arrow.up", svgShare, 12, s.Color{})
			ui.Text("分享")
		})
	ui.Box().Style(s.Of(stSoftBtn, s.Height(28), s.Padding(0, 9), s.FontSize(12))).Role(ui.RoleButton).Focusable().
		OnClick(func() { a.CopyText(asset.LocalPath, "附件路径") }).
		Children(func() {
			symbolIcon("doc.on.doc", svgCopy, 12, s.Color{})
			ui.Text("复制路径")
		})
}

func metaRow(label, value, fallback string) {
	if value == "" {
		value = fallback
	}
	ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
		ui.Text(label).Style(s.Width(60), s.NoShrink(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		ui.Text(value).Style(s.Grow(1), s.FontSize(12), s.LineHeight(1.55), s.TextColor(s.Palette.Text))
	})
}

func filterReadableAssets(assets []core.Asset, kind string) []core.Asset {
	out := make([]core.Asset, 0)
	for _, item := range assets {
		if item.Kind == kind && item.Readable {
			out = append(out, item)
		}
	}
	return out
}
