package uiapp

import (
	"fmt"
	"strings"

	"github.com/YL404/xclip/internal/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type kindFilterOption struct {
	kind  string
	label string
}

var kindFilters = []kindFilterOption{
	{"", "全部"},
	{"video", "视频"},
	{"image", "图片"},
	{"text", "文档"},
	{"code", "代码"},
	{"audio", "音频"},
}

var (
	stTopbar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
		s.Height(titleBarHeight), s.NoShrink(true),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLineSubtle),
		s.Background(s.Palette.Background),
	)
	stTopTitle = s.Of(
		s.FontSize(15.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true),
	)
	stTopCount = s.Of(
		s.FontSize(12), s.TextColor(s.Palette.TextMuted), stTabular, s.NoWrap(true),
	)

	stFilterBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12),
		s.Padding(8, 22), s.NoShrink(true),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLineSubtle),
		s.Background(s.Palette.Background),
	)
	stFilterChip = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
		s.Height(28), s.Padding(0, 10), s.Radius(6),
		s.FontSize(12.5), s.TextColor(s.Palette.TextMuted),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)
	stFilterChipActive = s.Of(
		stFilterChip,
		s.Background(colAccentSoft),
		s.TextColor(s.Palette.Accent),
		s.FontWeight(s.Semibold),
		s.Hover(s.Background(colAccentSoftHv), s.TextColor(s.Palette.Accent)),
	)
	stFilterChipDisabled = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
		s.Height(28), s.Padding(0, 10), s.Radius(6),
		s.FontSize(12.5), s.TextColor(s.Palette.TextMuted),
		s.Opacity(0.55),
	)

	stSelectedTagBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Wrap(true), s.Gap(6),
		s.Padding(8, 22, 0, 22), s.NoShrink(true),
	)
	stSelectedTagPill = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5),
		s.Height(24), s.Padding(0, 8), s.Radius(5),
		s.Background(colAccentSoft), s.TextColor(s.Palette.Accent),
		s.FontSize(12), s.FontWeight(s.Medium),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colAccentSoftHv)),
	)

	// 网格卡片样式：固定 1px 边框 + 选中态外环，彻底消除切换选中时的 1px 内缩抖动
	stCard = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(colCardBg),
		s.Radius(10), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(colLineCard),
		s.Cursor(s.CursorPointer),
		s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(colCardHover)),
	)
	stCardSelected = s.Of(
		stCard,
		s.BorderColor(s.Palette.Accent),
		s.Shadow(s.BoxShadow{Spread: 2, Color: s.Palette.Selection}),
	)
	stCardCover = s.Of(
		s.Width(s.Fill), s.Height(148), s.NoShrink(true),
		s.Background(colCoverBg), s.Overflow(s.Clip),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(colLineSubtle),
	)
	stCardBody = s.Of(
		s.Grow(1), s.Padding(10, 12, 11, 12), s.Gap(8), s.Justify(s.SpaceBetween), s.MinHeight(0),
	)
	stCardTitle = s.Of(
		s.FontSize(13.5), s.FontWeight(s.Medium), s.LineHeight(1.4),
		s.TextColor(s.Palette.Text), s.MaxLines(2),
	)
	stMiniTag = s.Of(
		s.Height(22), s.Padding(0, 7), s.Radius(4),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(colChipBg), s.TextColor(s.Palette.TextMuted),
		s.FontSize(11.5), s.NoWrap(true),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colAccentSoft), s.TextColor(s.Palette.Accent)),
	)
	stMoreTag = s.Of(
		s.Height(22), s.Padding(0, 6), s.Radius(4),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(colChipBg), s.TextColor(s.Palette.TextMuted),
		s.FontSize(11), stTabular, s.NoWrap(true),
	)
	stOverlayBadge = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
		s.Padding(2, 6), s.Radius(5),
		s.Background(colOverlayPill), s.TextColor(colOverlayText),
		s.FontSize(11), stTabular, s.NoWrap(true),
	)
	stPaperBundleBadge = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4),
		s.Padding(2, 6), s.Radius(5),
		s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted),
		s.BorderWidth(1), s.BorderColor(colLineCard),
		s.FontSize(10.5), stTabular, s.NoWrap(true),
	)
	stPlayPill = s.Of(
		s.Width(30), s.Height(30), s.Radius(15),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(colOverlayPill), s.TextColor(colOverlayText),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.Accent)),
	)
	stPendingDot = s.Of(
		s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true),
		s.Background(colPendingDot),
	)

	// 列表行样式：圆角干净悬停行，不再把圆角与全宽底边分割线混叠
	stListRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12),
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(8, 12), s.Radius(8),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	stListRowSelected = s.Of(
		stListRow,
		s.Background(colAccentSoft),
		s.Hover(s.Background(colAccentSoftHv)),
	)
	stListThumbMedia = s.Of(
		s.Width(64), s.Height(46), s.NoShrink(true), s.Radius(6), s.Overflow(s.Clip),
		s.Background(colCoverBg), s.BorderWidth(1), s.BorderColor(colMediaInset),
	)
	stListThumbIcon = s.Of(
		s.Width(64), s.Height(46), s.NoShrink(true), s.Radius(6), s.Overflow(s.Clip),
		s.Background(colPaperBg), s.BorderWidth(1), s.BorderColor(colLineCard),
		s.Align(s.Center), s.Justify(s.Center),
	)
	stListThumbCode = s.Of(
		s.Width(64), s.Height(46), s.NoShrink(true), s.Radius(6), s.Overflow(s.Clip),
		s.Background(colCodeBg), s.BorderWidth(1), s.BorderColor(colMediaInset),
		s.Align(s.Center), s.Justify(s.Center),
	)
	stMatchBadge = s.Of(
		s.Padding(1, 6), s.Radius(4),
		s.Background(colMatchBg), s.TextColor(colMatchText),
		s.FontSize(11), s.Font("monospace"), s.NoWrap(true),
	)
	stMatchHighlight = s.Of(
		s.Background(colMatchBg), s.TextColor(colMatchText),
		s.FontWeight(s.Semibold), s.Padding(0, 3), s.Radius(3),
	)
)

func (a *App) browsePane(bar ui.Reader[ui.TitleBar]) {
	ui.Column().Style(stMainColumn).Children(func() {
		a.topbar(bar)
		a.filterToolbar()
		a.activeTagChips()
		a.resultsArea()
	})
}

func (a *App) topbar(bar ui.Reader[ui.TitleBar]) {
	ui.Row().Style(s.Dynamic(func() s.Attr {
		leftPad := float32(16)
		if a.sidebarCollapsed.Get() {
			if tl := bar.Get().Left; tl > 0 {
				leftPad = tl + 12
			}
		}
		return s.Of(stTopbar, s.Padding(0, 20, 0, leftPad))
	})).DragWindow().Children(func() {
		// 侧边栏展开/收起按钮
		ui.Box().Style(stIconBtn).
			Role(ui.RoleButton).Focusable().
			Label(func() string {
				if a.sidebarCollapsed.Get() {
					return "显示侧边栏"
				}
				return "隐藏侧边栏"
			}).
			Tooltip("切换侧边栏 (⌘\\)").
			OnClick(a.ToggleSidebar).
			Children(func() {
				symbolIcon("sidebar.left", svgSidebar, 16, s.Color{})
			})

		// 当前视图标题与条数（合并顶栏与页面标题，避免双标题重复）
		ui.Row().Style(s.Align(s.Baseline), s.Gap(8), s.MinWidth(0), s.Grow(1)).Children(func() {
			ui.Text(a.pageTitle).Style(stTopTitle)
			ui.Text(func() string {
				if !a.catalogLoaded.Get() {
					return "读取中…"
				}
				return fmt.Sprintf("%d 条", len(a.visibleEntries.Get()))
			}).Style(stTopCount)
		})

		// 固定宽度搜索框：高频 ⌘K 聚焦不触发宽度布局跳动
		sf := ui.SearchField(a.searchInput).
			Placeholder("搜索标题、正文或代码 (⌘K)").
			OnChange(func() { a.onSearchInputChanged(a.searchInput.Peek()) }).
			OnSubmit(func() { a.applyQuery(strings.TrimSpace(a.searchInput.Peek())) })
		sf.Label("搜索内容").Style(s.Width(284), s.NoShrink(true))
		a.searchField = sf.Element

		// 原生收录菜单按钮（导入中显示状态并禁用防重复提交）
		ui.Row().
			Role(ui.RoleButton).Focusable().Label("收录内容").
			Disabled(a.importing).
			Menu(func(m *ui.Menu) {
				m.Item("收录文件夹…").Shortcut(ui.Cmd|ui.Shift, ui.KeyO).OnClick(a.ChooseFolderAndImport)
				m.Item("选择文件…").Shortcut(ui.Cmd, ui.KeyO).OnClick(a.ChooseFilesAndImport)
			}).
			Style(s.Dynamic(func() s.Attr {
				base := s.Of(
					s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
					s.Height(30), s.Padding(0, 10, 0, 11), s.Radius(6),
					s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
					s.FontSize(12.5), s.FontWeight(s.Semibold),
					s.NoShrink(true),
				)
				if a.importing.Get() {
					return s.Of(base, s.Opacity(0.72))
				}
				return s.Of(
					base,
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.AccentHover)),
					s.Pressed(s.Background(s.Palette.AccentPressed)),
				)
			})).
			Children(func() {
				ui.Show(a.importing, func() {
					ui.Text("收录中…").Style(s.TextColor(s.Palette.AccentText))
				}, func() {
					symbolIcon("plus", svgPlus, 13, s.Palette.AccentText)
					ui.Text("收录").Style(s.TextColor(s.Palette.AccentText))
					symbolIcon("chevron.down", svgChevronD, 11, s.Palette.AccentText)
				})
			})
	})
}

func (a *App) filterToolbar() {
	ui.Row().Style(stFilterBar).Children(func() {
		// 类型筛选筹码：计数为 0 的类型自动降噪禁用，避免无效空点击，并保持清晰对比度。
		ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Wrap(true), s.MinWidth(0), s.Grow(1)).Children(func() {
			for _, opt := range kindFilters {
				k := opt.kind
				label := opt.label
				countForKind := func() int {
					base := a.scopedBeforeKind.Get()
					if k == "" {
						return len(base)
					}
					n := 0
					for _, entry := range base {
						if hasAssetKind(entry.Assets, k) {
							n++
						}
					}
					return n
				}
				isDisabled := func() bool {
					return k != "" && a.kind.Get() != k && countForKind() == 0
				}

				ui.Box().
					Style(s.Dynamic(func() s.Attr {
						if a.kind.Get() == k {
							return stFilterChipActive
						}
						if isDisabled() {
							return stFilterChipDisabled
						}
						return stFilterChip
					})).
					Disabled(isDisabled).
					Role(ui.RoleButton).Focusable().
					Label("筛选" + label).
					OnClick(func() {
						if !isDisabled() {
							a.kind.Set(k)
						}
					}).
					Children(func() {
						ui.Text(label)
						ui.Text(func() string {
							return itoa(countForKind())
						}).Style(s.Dynamic(func() s.Attr {
							col := s.Palette.TextMuted
							if a.kind.Get() == k {
								col = s.Palette.Accent
							}
							return s.Of(s.FontSize(11.5), s.TextColor(col), stTabular)
						}))
					})
			}
		})

		// 排序选择 + 视图切换（网格 / 列表）
		ui.Row().Style(s.Gap(10), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			sortOpts := func() []string {
				if a.scope.Get() == ScopeRecent || a.sortMode.Get() == string(SortViewed) {
					return []string{string(SortViewed), string(SortNew), string(SortOld), string(SortTitle)}
				}
				return []string{string(SortNew), string(SortOld), string(SortTitle)}
			}
			ui.SelectNamed(a.sortMode, sortOpts, func(val string) string {
				switch SortMode(val) {
				case SortViewed:
					return "最近查看"
				case SortOld:
					return "最早收录"
				case SortTitle:
					return "按标题排列"
				default:
					return "最近收录"
				}
			}).Label("内容排序").Style(s.Width(118))

			ui.Segmented(a.viewIndex, "网格", "列表").Label("显示方式")
		})
	})
}

func (a *App) activeTagChips() {
	ui.Show(func() bool { return len(a.selectedTags.Get()) > 0 || a.query.Get() != "" }, func() {
		ui.Row().Style(stSelectedTagBar).Children(func() {
			ui.Show(func() bool { return a.query.Get() != "" }, func() {
				ui.Box().Style(stSelectedTagPill).
					Role(ui.RoleButton).Focusable().
					Label("清除搜索词").
					OnClick(a.ClearSearch).
					Children(func() {
						symbolIcon("magnifyingglass", svgSearch, 11, s.Color{})
						ui.Text(func() string { return "“" + a.query.Get() + "”" })
						symbolIcon("xmark", svgClose, 10, s.Color{})
					})
			})
			ui.For(a.selectedTags, func(slug string) string { return slug }, func(slug string) {
				ui.Box().Style(stSelectedTagPill).
					Role(ui.RoleButton).Focusable().
					Label("移除标签筛选 " + a.tagNamePeek(slug)).
					OnClick(func() { a.ToggleTag(slug) }).
					Children(func() {
						ui.Text(func() string { return a.tagName(slug) })
						symbolIcon("xmark", svgClose, 10, s.Color{})
					})
			})
			ui.Box().Style(stSideToggleLink).
				Role(ui.RoleButton).Focusable().
				Label("清除全部筛选").
				OnClick(a.ResetBrowse).
				Children(func() { ui.Text("清除筛选") })
		})
	})
}

func (a *App) resultsArea() {
	ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
		// 状态路由：错误 -> 首次加载 -> 空状态 -> 网格 / 列表
		ui.DynamicOn(func() string {
			if a.loadErr.Get() != "" {
				return "error"
			}
			if !a.catalogLoaded.Get() {
				return "loading"
			}
			if len(a.visibleEntries.Get()) == 0 {
				if len(a.catalog.Get()) == 0 {
					return "empty-catalog"
				}
				return "empty-filter"
			}
			if a.viewIndex.Get() == 1 {
				return "list"
			}
			return "grid"
		}, func(state string) {
			switch state {
			case "error":
				a.errorState()
			case "loading":
				a.loadingState()
			case "empty-catalog":
				a.emptyCatalogState()
			case "empty-filter":
				a.emptyFilterState()
			case "list":
				a.listView()
			default:
				a.gridView()
			}
		})
	})
}

func (a *App) loadingState() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
		ui.Spinner()
		ui.Text("正在读取本地内容库…").Style(stMutedLabel)
	})
}

func (a *App) errorState() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(32)).Children(func() {
		ui.Text("读取内容库失败").Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger))
		ui.Text(a.loadErr).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxWidth(480), s.TextAlign(s.Center))
		ui.Button("重试").OnClick(func() { a.Refresh(false) })
	})
}

func (a *App) emptyCatalogState() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(40)).Children(func() {
		symbolIcon("tray.and.arrow.down", svgFolder, 32, s.Palette.TextMuted)
		ui.Text("收录第一份值得保留的内容").Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text("支持文档、代码、图片、视频与整个文件夹，也可直接把文件拖入此窗口。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxWidth(420), s.TextAlign(s.Center))
		ui.Row().Style(s.Gap(10), s.MarginTop(6)).Children(func() {
			ui.PrimaryButton("选择文件…").OnClick(a.ChooseFilesAndImport)
			ui.Button("收录文件夹…").OnClick(a.ChooseFolderAndImport)
		})
	})
}

func (a *App) emptyFilterState() {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Padding(40)).Children(func() {
		symbolIcon("magnifyingglass", svgSearch, 28, s.Palette.TextMuted)
		ui.Text("没有找到匹配的内容").Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Text("试试更换关键词，或减少当前的标签和类型筛选。").
			Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		ui.Box().Style(s.MarginTop(6)).Children(func() {
			ui.Button("清除全部筛选").OnClick(a.ResetBrowse)
		})
	})
}

func (a *App) gridView() {
	ui.GridView(a.visibleEntries, func(e core.SearchResult) string { return e.ID }, func(entry core.SearchResult, r ui.ListRow) {
		a.entryCard(entry, r)
	}).
		CellSize(244, 248).
		Select(a.selectedID).
		ItemLabel(func(e core.SearchResult) string { return e.Title }).
		OnActivate(func(e core.SearchResult) { a.OpenEntry(e.ID, false) }).
		Label("内容网格").
		Style(s.Grow(1), s.MinHeight(0), s.Gap(16), s.Padding(16, 22, 28, 22))
}

func (a *App) listView() {
	ui.List(a.visibleEntries, func(e core.SearchResult) string { return e.ID }, func(entry core.SearchResult, r ui.ListRow) {
		a.entryListRow(entry, r)
	}).
		RowHeight(72).
		Select(a.selectedID).
		RowLabel(func(e core.SearchResult) string { return e.Title }).
		OnActivate(func(e core.SearchResult) { a.OpenEntry(e.ID, false) }).
		Label("内容列表").
		Style(s.Grow(1), s.MinHeight(0), s.Padding(10, 16, 28, 16))
}

func (a *App) entryCard(entry core.SearchResult, r ui.ListRow) {
	asset := primaryAsset(entry.Assets)
	card := ui.Column().
		Group().
		Style(s.Dynamic(func() s.Attr {
			if r.Selected() {
				return stCardSelected
			}
			return stCard
		})).
		OnClick(func() { a.OpenEntry(entry.ID, false) }).
		ContextMenu(func(m *ui.Menu) { a.buildEntryMenu(m, entry.Entry) })

	if asset != nil {
		if dragData, ok := a.AssetDragData(*asset); ok {
			card.DragData(dragData).DragStartDistance(8)
		}
	}

	card.Children(func() {
		a.cardCover(entry.Entry, asset)

		ui.Column().Style(stCardBody).Children(func() {
			ui.Text(entry.Title).Style(stCardTitle)

			ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6), s.Height(22), s.NoShrink(true)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(5), s.MinWidth(0), s.Grow(1), s.Overflow(s.Clip)).Children(func() {
					kind := "file"
					if asset != nil {
						kind = asset.Kind
					}
					sf, fb := assetSymbolName(kind)
					symbolIcon(sf, fb, 12, s.Palette.TextMuted)
					limit := min(len(entry.Tags), 2)
					for i := 0; i < limit; i++ {
						slug := entry.Tags[i]
						ui.Box().Style(stMiniTag).
							Role(ui.RoleButton).
							OnClick(func() { a.ToggleTag(slug) }).
							Children(func() { ui.Text(func() string { return a.tagName(slug) }) })
					}
					if extra := len(entry.Tags) - limit; extra > 0 {
						ui.Box().Style(stMoreTag).Children(func() {
							ui.Text(fmt.Sprintf("+%d", extra))
						})
					}
				})

				ui.Row().Style(s.Align(s.Center), s.Gap(5), s.NoShrink(true)).Children(func() {
					if strings.TrimSpace(entry.Summary) == "" {
						ui.Box().Style(stPendingDot).Tooltip("待提炼：尚无英文摘要")
					}
					ui.Text(relativeDate(entry.CreatedAt)).Style(s.Of(stTinyLabel, stTabular))
				})
			})
		})
	})
}

func (a *App) cardCover(entry core.Entry, asset *core.Asset) {
	uiCtx := ui.Current()
	bundle := bundleBadgeText(entry.Assets)
	isDarkSurface := asset != nil && (asset.Kind == "image" || asset.Kind == "video" || asset.Kind == "code")

	ui.ZStack().Style(stCardCover).Children(func() {
		if asset == nil {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
				symbolIcon("doc", svgDoc, 22, s.Palette.TextMuted)
				ui.Text("尚无附件").Style(stTinyLabel)
			})
			return
		}

		switch asset.Kind {
		case "image":
			imgSig := a.media.Image(*asset, 640, uiCtx)
			ui.Show(func() bool { return imgSig.Get() != nil }, func() {
				ui.Image(imgSig).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					symbolIcon("photo", svgImage, 22, s.Palette.TextMuted)
				})
			})
			imgCount := 0
			for _, it := range entry.Assets {
				if it.Kind == "image" {
					imgCount++
				}
			}
			if imgCount > 1 {
				ui.Box().Style(s.Of(stOverlayBadge, s.Position(s.Absolute), s.Right(8), s.Bottom(8))).Children(func() {
					ui.Text(fmt.Sprintf("%d 张", imgCount))
				})
			}

		case "video":
			vidSig := a.media.VideoPreview(*asset, uiCtx)
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colCodeBg)).Children(func() {
				ui.Show(func() bool { return vidSig.Get().Poster != nil }, func() {
					ui.Image(func() ui.ImageSource { return vidSig.Get().Poster }).
						Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				}, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
						symbolIcon("film", svgVideo, 24, colCodeMuted)
						ui.Text(func() string {
							if vidSig.Get().Loaded {
								return "视频文件"
							}
							return "生成封面中…"
						}).Style(s.FontSize(11.5), s.TextColor(colCodeMuted))
					})
				})
			})
			// 播放按钮（点击直达并自动播放）
			ui.Box().Style(s.Of(stPlayPill, s.Position(s.Absolute), s.Left(8), s.Bottom(8))).
				Role(ui.RoleButton).Label("播放视频").
				OnClick(func() { a.OpenEntry(entry.ID, true) }).
				Children(func() {
					symbolIcon("play.fill", svgPlay, 11, colOverlayText)
				})
			ui.Show(func() bool { return vidSig.Get().Duration > 0 }, func() {
				ui.Box().Style(s.Of(stOverlayBadge, s.Position(s.Absolute), s.Right(8), s.Bottom(8))).Children(func() {
					ui.Text(func() string { return formatDuration(vidSig.Get().Duration) })
				})
			})

		case "code":
			txtSig := a.media.Text(entry.ID, *asset, uiCtx)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colCodeBg), s.Padding(12, 13), s.Gap(6)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					symbolIcon("chevron.left.forwardslash.chevron.right", svgCode, 11, colCodeMuted)
					ui.Text(asset.Path).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(colCodeMuted), s.SingleLine(true))
				})
				ui.Text(func() string {
					raw := txtSig.Get()
					if raw == "" {
						return entry.Summary
					}
					lines := strings.Split(raw, "\n")
					if len(lines) > 6 {
						lines = lines[:6]
					}
					return strings.Join(lines, "\n")
				}).Style(s.Font("monospace"), s.FontSize(10.5), s.LineHeight(1.5), s.TextColor(colCodeText), s.MaxLines(6))
			})

		case "text":
			// 纸面底色与白色/深灰卡片拉开清晰亮度层；去掉封面内重复的“文档”小标签，直接突出正文摘录。
			txtSig := a.media.Text(entry.ID, *asset, uiCtx)
			name, _ := pathParts(asset.Path)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colPaperBg), s.Padding(12, 14, 11, 14), s.Gap(6), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(5)).Children(func() {
					ui.Text(name).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					ui.Text(func() string {
						if ex := contentExcerpt(txtSig.Get()); ex != "" {
							return ex
						}
						if entry.Summary != "" {
							return entry.Summary
						}
						return entry.Title
					}).Style(s.FontSize(12.5), s.LineHeight(1.55), s.TextColor(s.Palette.Text), s.MaxLines(4))
				})
				if bundle != "" {
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Row().Style(stPaperBundleBadge).Children(func() {
							symbolIcon("square.stack.3d.up", svgLayers, 11, s.Palette.TextMuted)
							ui.Text(bundle)
						})
					})
				}
			})

		default:
			sf, fb := assetSymbolName(asset.Kind)
			name, _ := pathParts(asset.Path)
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(12)).Children(func() {
				symbolIcon(sf, fb, 24, s.Palette.TextMuted)
				ui.Text(name).Style(s.FontSize(12), s.TextColor(s.Palette.Text), s.SingleLine(true))
				ui.Text(fmt.Sprintf("%s · %s", kindLabel(asset.Kind), formatBytes(asset.Size))).Style(s.Of(stTinyLabel, stTabular))
			})
		}

		// 非文档封面的多文件组合标识：避开视频播放按钮，统一置于左上角
		if bundle != "" && asset.Kind != "text" {
			badgeStyle := stPaperBundleBadge
			iconCol := s.Palette.TextMuted
			if isDarkSurface {
				badgeStyle = stOverlayBadge
				iconCol = colOverlayText
			}
			ui.Row().Style(s.Of(badgeStyle, s.Position(s.Absolute), s.Left(8), s.Top(8))).Children(func() {
				symbolIcon("square.stack.3d.up", svgLayers, 11, iconCol)
				ui.Text(bundle)
			})
		}

		// 右上角短码提示：静息态隐藏以保持封面纯净，悬停或键盘聚焦时浮现方便一键复制
		ui.Box().Style(s.Of(
			stOverlayBadge,
			s.Font("monospace"),
			s.Position(s.Absolute), s.Right(8), s.Top(8),
			s.Cursor(s.CursorPointer),
			s.Opacity(0),
			s.GroupHover(s.Opacity(0.92)),
			s.GroupFocusWithin(s.Opacity(0.92)),
			s.Hover(s.Opacity(1), s.Background(s.Palette.Accent)),
		)).
			Role(ui.RoleButton).Label("复制内容编码 #" + shortID(entry.ID)).
			Tooltip("复制内容编码").
			OnClick(func() { a.CopyEntryID(entry.ID) }).
			Children(func() {
				ui.Text("#" + shortID(entry.ID))
			})
	})
}

func (a *App) entryListRow(entry core.SearchResult, r ui.ListRow) {
	asset := primaryAsset(entry.Assets)
	uiCtx := ui.Current()
	match := firstMatch(entry)
	q := a.query.Peek()
	bundle := bundleBadgeText(entry.Assets)

	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(2, 0)).Children(func() {
		row := ui.Row().
			Style(s.Dynamic(func() s.Attr {
				if r.Selected() {
					return stListRowSelected
				}
				return stListRow
			})).
			OnClick(func() { a.OpenEntry(entry.ID, false) }).
			ContextMenu(func(m *ui.Menu) { a.buildEntryMenu(m, entry.Entry) })

		if asset != nil {
			if dragData, ok := a.AssetDragData(*asset); ok {
				row.DragData(dragData).DragStartDistance(8)
			}
		}

		row.Children(func() {
			// 左侧缩略图：图片/视频保持宽画幅，文档/代码/其他收紧为 44×44 精致类型块消除留白。
			if asset != nil && (asset.Kind == "image" || asset.Kind == "video") {
				ui.ZStack().Style(stListThumbMedia).Children(func() {
					switch asset.Kind {
					case "image":
						imgSig := a.media.Image(*asset, 320, uiCtx)
						ui.Show(func() bool { return imgSig.Get() != nil }, func() {
							ui.Image(imgSig).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						}, func() {
							ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								symbolIcon("photo", svgImage, 16, s.Palette.TextMuted)
							})
						})
					case "video":
						vidSig := a.media.VideoPreview(*asset, uiCtx)
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(colCodeBg)).Children(func() {
							ui.Show(func() bool { return vidSig.Get().Poster != nil }, func() {
								ui.Image(func() ui.ImageSource { return vidSig.Get().Poster }).
									Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
							}, func() {
								ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
									symbolIcon("film", svgVideo, 16, colCodeMuted)
								})
							})
						})
						ui.Box().Style(s.Of(
							s.Width(20), s.Height(20), s.Radius(10),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(colOverlayPill), s.Position(s.Absolute), s.Left(6), s.Bottom(6),
						)).Children(func() {
							symbolIcon("play.fill", svgPlay, 8, colOverlayText)
						})
					}
				})
			} else if asset != nil && asset.Kind == "code" {
				ui.Box().Style(stListThumbCode).Children(func() {
					symbolIcon("chevron.left.forwardslash.chevron.right", svgCode, 17, colCodeText)
				})
			} else {
				kind := "file"
				if asset != nil {
					kind = asset.Kind
				}
				sf, fb := assetSymbolName(kind)
				ui.Box().Style(stListThumbIcon).Children(func() {
					symbolIcon(sf, fb, 18, s.Palette.TextMuted)
				})
			}

			// 中间主文案区：标题 + 紧贴的多文件微标 / 命中高亮片段 / 备注或摘要
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
					ui.Text(entry.Title).Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true), s.MinWidth(0))
					if bundle != "" {
						ui.Row().Style(s.Of(stPaperBundleBadge, s.NoShrink(true))).Children(func() {
							symbolIcon("square.stack.3d.up", svgLayers, 11, s.Palette.TextMuted)
							ui.Text(bundle)
						})
					}
				})

				if q != "" && match != nil && strings.TrimSpace(match.Snippet) != "" {
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
						loc := "信息命中"
						if match.Path != "" {
							loc = match.Path
							if match.Line > 0 {
								loc = fmt.Sprintf("%s:%d", match.Path, match.Line)
							}
						}
						ui.Text(loc).Style(stMatchBadge)
						renderHighlightedSnippet(strings.TrimSpace(match.Snippet), q)
					})
				} else {
					desc := entry.Note
					if desc == "" {
						desc = entry.Summary
					}
					if desc == "" {
						desc = fmt.Sprintf("%d 个文件，已保存在本地库", len(entry.Assets))
					}
					ui.Text(desc).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				}
			})

			// 右侧标签 + 可点击短码 + 待提炼圆点 + 日期
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
				limit := min(len(entry.Tags), 2)
				for i := 0; i < limit; i++ {
					slug := entry.Tags[i]
					ui.Box().Style(stMiniTag).
						Role(ui.RoleButton).
						OnClick(func() { a.ToggleTag(slug) }).
						Children(func() { ui.Text(func() string { return a.tagName(slug) }) })
				}
				if extra := len(entry.Tags) - limit; extra > 0 {
					ui.Box().Style(stMoreTag).Children(func() {
						ui.Text(fmt.Sprintf("+%d", extra))
					})
				}
				ui.Box().Style(s.Of(stMiniTag, s.Font("monospace"), s.FontSize(11))).
					Role(ui.RoleButton).Label("复制内容编码 #" + shortID(entry.ID)).
					Tooltip("点击复制内容编码").
					OnClick(func() { a.CopyEntryID(entry.ID) }).
					Children(func() { ui.Text("#" + shortID(entry.ID)) })
				ui.Row().Style(s.Align(s.Center), s.Justify(s.End), s.Gap(5), s.Width(66), s.NoShrink(true)).Children(func() {
					if strings.TrimSpace(entry.Summary) == "" {
						ui.Box().Style(stPendingDot).Tooltip("待提炼：尚无英文摘要")
					}
					ui.Text(relativeDate(entry.CreatedAt)).Style(s.Of(stTinyLabel, stTabular))
				})
			})
		})
	})
}

func renderHighlightedSnippet(snippet, query string) {
	segs := splitHighlightSegments(snippet, query)
	ui.RichText(func() {
		for _, seg := range segs {
			if seg.match {
				ui.Text(seg.text).Style(stMatchHighlight)
			} else {
				ui.Text(seg.text)
			}
		}
	}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
}

func (a *App) buildEntryMenu(m *ui.Menu, entry core.Entry) {
	asset := primaryAsset(entry.Assets)
	m.Item("打开阅读").Shortcut(0, ui.KeyEnter).OnClick(func() { a.OpenEntry(entry.ID, false) })
	if asset != nil {
		m.Item("快速查看").Shortcut(0, ui.KeySpace).OnClick(func() { a.QuickLookAsset(asset.ID) })
		m.Item("在访达中显示").OnClick(func() { a.RevealAsset(asset.ID) })
		m.Item("分享…").OnClick(func() { a.ShareAsset(asset.ID, entry.Title) })
	}
	m.Separator()
	m.Item("复制内容编码 #" + shortID(entry.ID)).OnClick(func() { a.CopyEntryID(entry.ID) })
	if asset != nil {
		m.Item("复制附件本地路径").OnClick(func() { a.CopyText(asset.LocalPath, "附件路径") })
	}
	m.Item("编辑信息…").OnClick(func() {
		cp := entry
		a.editTarget.Set(&cp)
	})
	m.Separator()
	m.Item("删除条目…").Danger().OnClick(func() { a.RequestDeleteEntry(entry) })
}
