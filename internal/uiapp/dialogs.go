package uiapp

import (
	"fmt"
	"slices"
	"strings"

	"github.com/YL404/xclip/internal/core"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

func (a *App) dialogsAndOverlays(bar ui.Reader[ui.TitleBar]) {
	a.readerOverlay(bar)
	a.lightboxOverlay(bar)
	a.editEntryDialog()
	a.deleteConfirmDialog()
	a.helpShortcutsDialog()
	a.commandPaletteOverlay()
	a.dropZoneOverlay()
}

// editEntryDialog 提供可交互标签点选、新增标签实时解析预览、400 字符摘要计数与未保存防误关。
func (a *App) editEntryDialog() {
	ui.DialogFor(a.editTarget, func(entry *core.Entry, panel ui.Element) {
		panel.Label("编辑内容").Style(
			s.Width(520), s.MaxWidth(s.Percent(92)),
			s.Padding(22, 24), s.Gap(14),
			s.Background(s.Palette.Surface), s.Radius(12),
			s.BorderWidth(1), s.BorderColor(s.LightDark(s.Transparent, s.Palette.Border)),
			s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: s.LightDark(s.RGBA(12, 16, 24, 0.22), s.RGBA(0, 0, 0, 0.45))}),
		)

		origTags := slices.Clone(entry.Tags)
		titleSig := ui.NewSignal(entry.Title)
		summarySig := ui.NewSignal(entry.Summary)
		noteSig := ui.NewSignal(entry.Note)
		chosenTags := ui.NewSignalFunc(slices.Clone(entry.Tags), slices.Equal[[]string])
		extraTagsSig := ui.NewSignal("")
		errSig := ui.NewSignal("")
		savingSig := ui.NewSignal(false)
		confirmDiscard := ui.NewSignal(false)
		forceClose := false

		isDirty := func() bool {
			if titleSig.Peek() != entry.Title ||
				summarySig.Peek() != entry.Summary ||
				noteSig.Peek() != entry.Note ||
				strings.TrimSpace(extraTagsSig.Peek()) != "" {
				return true
			}
			return !slices.Equal(chosenTags.Peek(), origTags)
		}

		// 若有未保存更改，第一次按 Esc / 点遮罩先提示确认，避免误丢输入。
		ui.Watch(func() *core.Entry { return a.editTarget.Get() }, func(cur, prev *core.Entry) {
			if cur == nil && prev == entry && !forceClose && isDirty() && !confirmDiscard.Peek() {
				confirmDiscard.Set(true)
				a.editTarget.Set(entry)
			}
		})

		requestClose := func() {
			if !isDirty() || confirmDiscard.Peek() {
				forceClose = true
				a.editTarget.Set(nil)
				return
			}
			confirmDiscard.Set(true)
		}

		dismissNow := func() {
			forceClose = true
			a.editTarget.Set(nil)
		}

		toggleChosen := func(slug string) {
			confirmDiscard.Set(false)
			cur := chosenTags.Peek()
			if slices.Contains(cur, slug) {
				next := make([]string, 0, len(cur))
				for _, t := range cur {
					if t != slug {
						next = append(next, t)
					}
				}
				chosenTags.Set(next)
			} else {
				chosenTags.Set(append(slices.Clone(cur), slug))
			}
		}

		save := func() {
			if savingSig.Peek() {
				return
			}
			title := strings.TrimSpace(titleSig.Peek())
			if title == "" {
				errSig.Set("标题不能为空")
				return
			}
			summary := strings.TrimSpace(summarySig.Peek())
			if len([]rune(summary)) > 400 {
				errSig.Set("英文摘要不能超过 400 个字符")
				return
			}
			mergedTags := slices.Clone(chosenTags.Peek())
			for _, part := range strings.Split(extraTagsSig.Peek(), ",") {
				if trimmed := strings.TrimSpace(part); trimmed != "" && !slices.Contains(mergedTags, trimmed) {
					mergedTags = append(mergedTags, trimmed)
				}
			}

			savingSig.Set(true)
			errSig.Set("")
			note := noteSig.Peek()
			patch := core.Patch{
				Title:   &title,
				Summary: &summary,
				Note:    &note,
				Tags:    &mergedTags,
			}
			if err := a.SaveEntryPatch(entry.ID, patch); err != nil {
				errSig.Set(err.Error())
				savingSig.Set(false)
				return
			}
			savingSig.Set(false)
			forceClose = true
			a.editTarget.Set(nil)
		}

		// 标题栏
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("编辑内容").Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Label("关闭编辑").
				OnClick(requestClose).
				Children(func() { symbolIcon("xmark", svgClose, 15, s.Color{}) })
		})

		// 标题字段：将初始选区置于开头，避免长标题打开时前半段被滚出视野
		ui.Column().Style(s.Gap(5)).Children(func() {
			ui.Text("标题").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			titleField := ui.TextInput(titleSig).
				OnChange(func() { confirmDiscard.Set(false) }).
				OnSubmit(save)
			titleField.Label("标题")
			titleField.Focus()
			titleField.SetTextSelection(0, 0)
		})

		// 英文摘要字段（含实时字符数）
		ui.Column().Style(s.Gap(5)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("英文摘要").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.Text(func() string {
					n := len([]rune(strings.TrimSpace(summarySig.Get())))
					return fmt.Sprintf("%d / 400", n)
				}).Style(s.Dynamic(func() s.Attr {
					col := s.Palette.TextMuted
					if len([]rune(strings.TrimSpace(summarySig.Get()))) > 400 {
						col = s.Palette.Danger
					}
					return s.Of(s.FontSize(11.5), s.TextColor(col), stTabular)
				}))
			})
			ui.TextArea(summarySig).
				OnChange(func() { confirmDiscard.Set(false) }).
				Placeholder("用 1–2 句单行英文概括内容").
				Label("英文摘要").
				Style(s.Height(76))
		})

		// 个人备注字段
		ui.Column().Style(s.Gap(5)).Children(func() {
			ui.Text("个人备注").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			ui.TextArea(noteSig).
				OnChange(func() { confirmDiscard.Set(false) }).
				Placeholder("补充自己的想法或使用场景").
				Label("个人备注").
				Style(s.Height(66))
		})

		// 已有标签快速点选 + 新增标签输入与实时解析预览
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text("标签").Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			allTags := a.tags.Peek()
			if len(allTags) > 0 {
				ui.ScrollView().Style(s.MaxHeight(92)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Gap(6)).Children(func() {
						for _, t := range allTags {
							slug := t.Slug
							name := t.Name
							ui.Box().
								Style(s.Dynamic(func() s.Attr {
									if slices.Contains(chosenTags.Get(), slug) {
										return stFilterChipActive
									}
									return s.Of(stFilterChip, s.Background(colChipBg))
								})).
								Role(ui.RoleButton).Focusable().
								Label("切换标签 " + name).
								OnClick(func() { toggleChosen(slug) }).
								Children(func() {
									ui.Text(name)
								})
						}
					})
				})
			}
			ui.TextInput(extraTagsSig).
				OnChange(func() { confirmDiscard.Set(false) }).
				Placeholder("新增标签，逗号分隔，如 interaction:交互设计").
				OnSubmit(save).
				Label("新增标签")

			ui.DynamicOn(func() string { return strings.TrimSpace(extraTagsSig.Get()) }, func(raw string) {
				if raw == "" {
					ui.Text("点击上方标签快速增删；新建标签使用 英文标识:中文名称 格式。").Style(stTinyLabel)
					return
				}
				parsed := parseTagDrafts(raw, allTags)
				ui.Row().Style(s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
					for _, p := range parsed {
						if p.valid {
							ui.Box().Style(s.Of(stSelectedTagPill, s.Height(22), s.FontSize(11.5))).Children(func() {
								ui.Text("+ " + p.display)
							})
						} else {
							ui.Text(fmt.Sprintf("“%s”需使用 英文标识:中文名称 格式", p.raw)).Style(s.FontSize(11.5), s.TextColor(colWarningText))
						}
					}
				})
			})
		})

		ui.Show(confirmDiscard, func() {
			ui.Row().Style(
				s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10),
				s.Padding(8, 12), s.Radius(8), s.Background(colWarningBg),
			).Children(func() {
				ui.Text("有未保存的更改，确认要放弃吗？").Style(s.FontSize(12.5), s.TextColor(colWarningText))
				ui.Box().Style(s.Of(stDangerBtn, s.Height(26), s.Padding(0, 9), s.FontSize(12))).
					Role(ui.RoleButton).Focusable().
					OnClick(dismissNow).
					Children(func() { ui.Text("放弃更改") })
			})
		})

		ui.Show(func() bool { return errSig.Get() != "" }, func() {
			ui.Text(errSig).Style(s.FontSize(12.5), s.TextColor(s.Palette.Danger))
		})

		ui.Row().Style(s.Justify(s.End), s.Gap(8), s.MarginTop(4)).Children(func() {
			ui.Button("取消").OnClick(requestClose)
			ui.PrimaryButton("保存更改").Disabled(savingSig).OnClick(save)
		})
	})
}

type tagDraft struct {
	raw     string
	display string
	valid   bool
}

func parseTagDrafts(raw string, existing []core.Tag) []tagDraft {
	existingBySlug := make(map[string]string, len(existing))
	for _, t := range existing {
		existingBySlug[t.Slug] = t.Name
	}
	parts := strings.Split(raw, ",")
	out := make([]tagDraft, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if name, ok := existingBySlug[trimmed]; ok {
			out = append(out, tagDraft{raw: trimmed, display: name, valid: true})
			continue
		}
		if slug, name, ok := strings.Cut(trimmed, ":"); ok {
			slug = strings.TrimSpace(slug)
			name = strings.TrimSpace(name)
			if slug != "" && name != "" {
				out = append(out, tagDraft{raw: trimmed, display: fmt.Sprintf("%s (%s)", name, slug), valid: true})
				continue
			}
		}
		out = append(out, tagDraft{raw: trimmed, valid: false})
	}
	return out
}

func (a *App) deleteConfirmDialog() {
	openSig := ui.NewSignal(false)
	ui.Watch(func() bool { return a.deleteTarget.Get() != nil }, func(v, _ bool) {
		openSig.Set(v)
	})
	ui.Watch(func() bool { return openSig.Get() }, func(v, _ bool) {
		if !v && a.deleteTarget.Peek() != nil {
			a.deleteTarget.Set(nil)
		}
	})

	ui.AlertDialog(
		openSig,
		"确认删除这条内容？",
		func() string {
			if e := a.deleteTarget.Get(); e != nil {
				return fmt.Sprintf("“%s”将从内容库移除（未被引用的底层文件可通过 xclip prune 清理）。", e.Title)
			}
			return ""
		},
		ui.AlertButton{Label: "取消", OnClick: func() { a.deleteTarget.Set(nil) }},
		ui.AlertButton{Label: "删除条目", Destructive: true, OnClick: a.ConfirmDeleteEntry},
	)
}

func (a *App) lightboxOverlay(bar ui.Reader[ui.TitleBar]) {
	ui.DialogBase(a.lightboxOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Of(stReaderBackdrop, s.Background(s.RGBA(8, 10, 14, 0.88))))
		panel.Label("查看大图").Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Transparent))

		entryImages := func(e *core.Entry) []core.Asset {
			if e == nil {
				return nil
			}
			out := make([]core.Asset, 0)
			for _, item := range e.Assets {
				if item.Kind == "image" {
					out = append(out, item)
				}
			}
			return out
		}
		images := func() []core.Asset { return entryImages(a.readerEntry.Get()) }
		step := func(delta int) {
			imgs := entryImages(a.readerEntry.Peek())
			if len(imgs) == 0 {
				return
			}
			next := a.lightboxIndex.Peek() + delta
			if next < 0 {
				next = 0
			}
			if next >= len(imgs) {
				next = len(imgs) - 1
			}
			a.lightboxIndex.Set(next)
			a.readerAssetID.Set(imgs[next].ID)
		}

		ui.Shortcut(0, ui.KeyLeft, func() { step(-1) })
		ui.Shortcut(0, ui.KeyRight, func() { step(1) })

		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			// 顶部暗色工具条：避开窗口控制按钮（如 macOS 红绿灯），支持拖拽窗口
			ui.Row().Style(s.Dynamic(func() s.Attr {
				tb := bar.Get()
				leftPad := float32(20)
				if tb.Left > 0 {
					leftPad = tb.Left + 12
				}
				rightPad := float32(20)
				if tb.Right > 0 {
					rightPad = tb.Right + 12
				}
				return s.Of(
					s.Height(titleBarHeight), s.Padding(0, rightPad, 0, leftPad),
					s.Align(s.Center), s.Gap(10),
					s.Background(s.RGBA(14, 16, 20, 0.85)),
				)
			})).DragWindow().Children(func() {
				ui.Text(func() string {
					imgs := images()
					idx := a.lightboxIndex.Get()
					if idx < 0 || idx >= len(imgs) {
						return ""
					}
					return fmt.Sprintf("%s  (%d / %d)", imgs[idx].Path, idx+1, len(imgs))
				}).Style(s.FontSize(13), s.TextColor(colOverlayText), stTabular, s.SingleLine(true), s.Grow(1))

				ui.Box().Style(s.Of(stIconBtn, s.TextColor(colOverlayText))).Role(ui.RoleButton).Label("上一张").
					Disabled(func() bool { return a.lightboxIndex.Get() <= 0 }).
					OnClick(func() { step(-1) }).
					Children(func() { symbolIcon("chevron.left", svgLeft, 15, colOverlayText) })

				ui.Box().Style(s.Of(stIconBtn, s.TextColor(colOverlayText))).Role(ui.RoleButton).Label("下一张").
					Disabled(func() bool { return a.lightboxIndex.Get() >= len(images())-1 }).
					OnClick(func() { step(1) }).
					Children(func() { symbolIcon("chevron.right", svgRight, 15, colOverlayText) })

				ui.Box().Style(s.Of(stIconBtn, s.TextColor(colOverlayText))).Role(ui.RoleButton).Label("关闭大图").
					OnClick(func() { a.lightboxOpen.Set(false) }).
					Children(func() { symbolIcon("xmark", svgClose, 16, colOverlayText) })
			})

			// 图片主画布
			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Padding(24), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorZoomOut)).
				OnClick(func() { a.lightboxOpen.Set(false) }).
				Children(func() {
					ui.DynamicOn(func() string {
						imgs := images()
						idx := a.lightboxIndex.Get()
						if idx < 0 || idx >= len(imgs) {
							return ""
						}
						return imgs[idx].ID
					}, func(_ string) {
						imgs := entryImages(a.readerEntry.Peek())
						idx := a.lightboxIndex.Peek()
						if idx < 0 || idx >= len(imgs) {
							return
						}
						imgSig := a.media.Image(imgs[idx], 2400, ui.Current())
						ui.Show(func() bool { return imgSig.Get() != nil }, func() {
							ui.Image(imgSig).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
						}, func() {
							ui.Spinner()
						})
					})
				})
		})
	})
}

func (a *App) helpShortcutsDialog() {
	ui.Dialog(a.helpOpen, func(panel ui.Element) {
		panel.Label("快捷键与说明").Style(
			s.Width(450), s.MaxWidth(s.Percent(90)),
			s.Padding(22, 24), s.Gap(12),
			s.Background(s.Palette.Surface), s.Radius(12),
			s.BorderWidth(1), s.BorderColor(s.LightDark(s.Transparent, s.Palette.Border)),
			s.Shadow(s.BoxShadow{Y: 18, Blur: 48, Color: s.LightDark(s.RGBA(12, 16, 24, 0.22), s.RGBA(0, 0, 0, 0.45))}),
		)
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("阅读与检索").Style(s.FontSize(17), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Box().Style(stIconBtn).Role(ui.RoleButton).Label("关闭说明").
				OnClick(func() { a.helpOpen.Set(false) }).
				Children(func() { symbolIcon("xmark", svgClose, 15, s.Color{}) })
		})
		ui.Text("一条内容可同时保存文档、代码、图片与视频原件。支持直接将文件或文件夹拖入窗口收录，也可将卡片或文件行拖出到访达和其他应用。").
			Style(s.FontSize(13), s.LineHeight(1.65), s.TextColor(s.Palette.TextMuted))

		ui.Column().Style(s.Gap(8), s.PaddingTop(10), s.BorderWidth(1, 0, 0, 0), s.BorderColor(colLineSubtle)).Children(func() {
			shortcutRow("聚焦搜索框", "⌘ K / /")
			shortcutRow("打开命令面板（操作、标签、条目）", "⌘ ⇧ P")
			shortcutRow("选择文件 / 文件夹收录", "⌘ O / ⌘ ⇧ O")
			shortcutRow("网格 / 列表视图", "⌘ 1 / ⌘ 2")
			shortcutRow("显示 / 隐藏侧边栏", "⌘ \\")
			shortcutRow("快速查看选中条目", "空格")
			shortcutRow("阅读器切上 / 下一条", "← / →")
			shortcutRow("阅读器切视图标签", "⌘ 1 – 4")
			shortcutRow("阅读器信息栏 / 编辑 / 复制编码", "⌘ I / ⌘ E / ⌘ ⇧ C")
			shortcutRow("关闭浮层 / 清除搜索", "Esc")
		})
	})
}

func shortcutRow(label, keys string) {
	ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		ui.Text(label).Style(s.FontSize(13), s.TextColor(s.Palette.Text))
		ui.Box().Style(s.Padding(2, 7), s.Radius(5), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text(keys).Style(s.Font("monospace"), s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func (a *App) commandPaletteOverlay() {
	itemsFn := func() []command.Item {
		tags := a.tags.Get()
		catalog := a.catalog.Get()
		items := make([]command.Item, 0, 12+len(tags)+min(len(catalog), 24))

		items = append(items,
			command.Item{ID: "import-files", Title: "选择文件收录…", Detail: "一次可选择多个文件", Keywords: "import add file 收录 文件", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyO}},
			command.Item{ID: "import-folder", Title: "收录文件夹…", Detail: "把整个目录作为一条内容保存", Keywords: "import folder dir 目录", Shortcut: ui.KeyShortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyO}},
			command.Item{ID: "view-grid", Title: "切换到网格视图", Detail: "以视觉封面浏览内容库", Keywords: "grid 网格", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.Key1}},
			command.Item{ID: "view-list", Title: "切换到列表视图", Detail: "高密度展示标题、摘要与命中片段", Keywords: "list 列表", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.Key2}},
			command.Item{ID: "scope-all", Title: "查看全部内容", Detail: "清除当前筛选条件", Keywords: "all reset 全部"},
			command.Item{ID: "scope-recent", Title: "查看最近浏览", Detail: "按最近打开顺序排列", Keywords: "recent history 最近"},
			command.Item{ID: "scope-pending", Title: "查看待提炼条目", Detail: "尚无英文摘要的内容", Keywords: "pending summary 待提炼"},
			command.Item{ID: "theme-cycle", Title: "切换深浅外观", Detail: "在跟随系统、浅色、深色之间切换", Keywords: "theme dark light 外观 主题"},
			command.Item{ID: "toggle-sidebar", Title: "显示 / 隐藏侧边栏", Detail: "腾出更多浏览与阅读空间", Keywords: "sidebar 侧栏", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyBackslash}},
			command.Item{ID: "toggle-inspector", Title: "显示 / 隐藏阅读器信息栏", Detail: "展开或收起右侧摘要、备注与附件栏", Keywords: "inspector info 信息栏 侧栏", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyI}},
			command.Item{ID: "refresh", Title: "刷新本地内容库", Detail: "重新加载数据库与标签统计", Keywords: "refresh reload 刷新", Shortcut: ui.KeyShortcut{Mods: ui.Cmd, Key: ui.KeyR}},
			command.Item{ID: "help", Title: "快捷键与使用说明", Detail: "查看所有键盘操作提示", Keywords: "help shortcut 帮助 快捷键"},
		)

		for _, t := range tags {
			items = append(items, command.Item{
				ID:       "tag:" + t.Slug,
				Title:    "标签：" + t.Name,
				Detail:   fmt.Sprintf("%s · %d 条", t.Slug, t.Count),
				Keywords: "tag 标签 " + t.Slug + " " + t.Name,
			})
		}

		limit := min(len(catalog), 24)
		for i := 0; i < limit; i++ {
			e := catalog[i]
			sid := shortID(e.ID)
			items = append(items, command.Item{
				ID:       "entry:" + e.ID,
				Title:    e.Title,
				Detail:   fmt.Sprintf("#%s · %s", sid, relativeDate(e.CreatedAt)),
				Keywords: sid + " " + e.Title + " " + e.Summary,
			})
		}

		return items
	}

	command.Palette(a.palette, itemsFn, func(id string) {
		switch {
		case strings.HasPrefix(id, "tag:"):
			slug := strings.TrimPrefix(id, "tag:")
			a.CloseReader()
			a.scope.Set(ScopeAll)
			a.selectedTags.Set([]string{slug})
		case strings.HasPrefix(id, "entry:"):
			entryID := strings.TrimPrefix(id, "entry:")
			a.OpenEntry(entryID, false)
		case id == "import-files":
			a.ChooseFilesAndImport()
		case id == "import-folder":
			a.ChooseFolderAndImport()
		case id == "view-grid":
			a.SetViewIndex(0)
		case id == "view-list":
			a.SetViewIndex(1)
		case id == "scope-all":
			a.ResetBrowse()
		case id == "scope-recent":
			a.SelectScope(ScopeRecent)
		case id == "scope-pending":
			a.SelectScope(ScopePending)
		case id == "theme-cycle":
			a.CycleThemeMode()
		case id == "toggle-sidebar":
			a.ToggleSidebar()
		case id == "toggle-inspector":
			a.ToggleInspector()
		case id == "refresh":
			a.media.Clear()
			a.Refresh(true)
			a.toast("正在刷新内容库")
		case id == "help":
			a.helpOpen.Set(true)
		}
	})
}

func (a *App) dropZoneOverlay() {
	ui.Show(a.dragOver, func() {
		ui.Box().Style(s.Of(
			s.Position(s.Absolute), s.Top(12), s.Right(12), s.Bottom(12), s.Left(12),
			s.Radius(14), s.Background(colDropScrim),
			s.BorderWidth(2), s.BorderStyle(s.Dashed), s.BorderColor(s.Palette.Accent),
			s.Align(s.Center), s.Justify(s.Center),
		)).Children(func() {
			ui.Column().Style(
				s.Padding(20, 32), s.Radius(12), s.Gap(8), s.Align(s.Center),
				s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
				s.Shadow(s.BoxShadow{Y: 10, Blur: 32, Color: s.RGBA(0, 0, 0, 0.16)}),
			).Children(func() {
				symbolIcon("tray.and.arrow.down.fill", svgFolder, 28, s.Palette.Accent)
				ui.Text("松开以收录到本地内容库").Style(s.FontSize(16), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Text("支持单个或多个文件，以及整个文件夹").Style(stMutedLabel)
			})
		})
	})
}
