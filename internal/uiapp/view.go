package uiapp

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// View 是 XClip 主窗口的根原生视图，直接交给 mygo.WindowOptions.Content = ui.View(app.View)。
func (a *App) View() {
	c := ui.Current()
	a.uiCtx = c

	// 安装独立设计的明暗原生主题（MyGo 自动根据系统/SetSource 切换并响应辅助功能偏好）
	c.SetThemes(NewLightTheme(), NewDarkTheme())

	// 启用窗口原生毛玻璃材质时，让根容器保持透明以便侧边栏透出桌面背景
	vibrant := c.Vibrancy()
	bar := c.TitleBar()
	activeWin := c.WindowActive()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(s.Palette.Background)
	}))

	// 持久化视图模式切换（仅在非搜索态保存用户偏好）
	ui.Watch(func() int { return a.viewIndex.Get() }, func(v, prev int) {
		if v != prev && a.query.Peek() == "" {
			a.savedView = v
			if v == 1 {
				_ = a.prefs.Set("view", "list")
			} else {
				_ = a.prefs.Set("view", "grid")
			}
		}
	})

	// 订阅后台数据库文件变更（如 CLI 写入新内容）并在窗口销毁时清理
	if a.unsubWatch != nil {
		a.unsubWatch()
	}
	a.unsubWatch = a.rt.Subscribe(func() {
		postUI(a.uiCtx, func() {
			a.media.Clear()
			a.Refresh(true)
		})
	})
	ui.OnCleanup(func() {
		if a.unsubWatch != nil {
			a.unsubWatch()
			a.unsubWatch = nil
		}
		if a.debounceEnd != nil {
			a.debounceEnd()
			a.debounceEnd = nil
		}
	})

	// 首次加载内容库
	if !a.catalogLoaded.Peek() {
		a.Refresh(false)
	}

	// 全局窗口快捷键
	a.registerShortcuts()

	// 主工作区容器：支持外部文件直接拖入收录
	ui.ZStack().
		Style(s.Width(s.Fill), s.Height(s.Fill)).
		OnFileDragOver(func(over bool) { a.dragOver.Set(over) }).
		OnFileDrop(func(files []string) {
			a.dragOver.Set(false)
			a.ImportPaths(files)
		}).
		Children(func() {
			ui.Row().Style(stRootRow).Children(func() {
				a.sidebarPane(vibrant, bar, activeWin)
				ui.Show(func() bool { return !a.sidebarCollapsed.Get() }, func() {
					ui.Box().Style(stVerticalLine)
				})
				a.browsePane(bar)
			})
			a.dialogsAndOverlays(bar)
		})
}

func (a *App) registerShortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyK, a.FocusSearch)
	ui.Shortcut(0, ui.KeySlash, func() {
		if ui.Current().FocusTakesText() || a.readerOpen.Peek() {
			return
		}
		a.FocusSearch()
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyP, a.OpenCommandPalette)
	ui.Shortcut(ui.Cmd, ui.KeyO, a.ChooseFilesAndImport)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyO, a.ChooseFolderAndImport)
	ui.Shortcut(ui.Cmd, ui.KeyR, func() {
		a.media.Clear()
		a.Refresh(true)
		a.toast("正在刷新内容库")
	})
	ui.Shortcut(ui.Cmd, ui.Key1, func() {
		if a.readerOpen.Peek() {
			return
		}
		a.SetViewIndex(0)
	})
	ui.Shortcut(ui.Cmd, ui.Key2, func() {
		if a.readerOpen.Peek() {
			return
		}
		a.SetViewIndex(1)
	})
	ui.Shortcut(ui.Cmd, ui.KeyBackslash, a.ToggleSidebar)
	ui.Shortcut(0, ui.KeySpace, func() {
		if ui.Current().FocusTakesText() || a.readerOpen.Peek() || a.palette.Open.Peek() || a.helpOpen.Peek() {
			return
		}
		selID := a.selectedID.Peek()
		if selID == "" {
			return
		}
		for _, item := range a.visibleEntries.Get() {
			if item.ID == selID {
				if asset := primaryAsset(item.Assets); asset != nil {
					a.QuickLookAsset(asset.ID)
				}
				return
			}
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.readerOpen.Peek() || a.palette.Open.Peek() || a.helpOpen.Peek() || a.editTarget.Peek() != nil || a.deleteTarget.Peek() != nil {
			return
		}
		if a.query.Peek() != "" || a.searchInput.Peek() != "" {
			a.ClearSearch()
		}
	})
}

// InstallAppMenu 配置原生应用菜单栏（macOS 顶部菜单栏）。
func (a *App) InstallAppMenu() {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{
			Label: "文件",
			Submenu: []*mygo.MenuItem{
				{
					Label:       "选择文件收录…",
					Accelerator: "CmdOrCtrl+O",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, a.ChooseFilesAndImport) },
				},
				{
					Label:       "收录文件夹…",
					Accelerator: "CmdOrCtrl+Shift+O",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, a.ChooseFolderAndImport) },
				},
				{Type: mygo.MenuItemSeparator},
				{
					Label:       "刷新内容库",
					Accelerator: "CmdOrCtrl+R",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						postUI(a.uiCtx, func() {
							a.media.Clear()
							a.Refresh(true)
						})
					},
				},
				{Type: mygo.MenuItemSeparator},
				{Role: mygo.RoleClose},
			},
		},
		{Role: mygo.RoleEditMenu},
		{
			Label: "视图",
			Submenu: []*mygo.MenuItem{
				{
					Label:       "聚焦搜索",
					Accelerator: "CmdOrCtrl+K",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, a.FocusSearch) },
				},
				{
					Label:       "命令面板…",
					Accelerator: "CmdOrCtrl+Shift+P",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, a.OpenCommandPalette) },
				},
				{Type: mygo.MenuItemSeparator},
				{
					Label:       "网格视图",
					Accelerator: "CmdOrCtrl+1",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, func() { a.SetViewIndex(0) }) },
				},
				{
					Label:       "列表视图",
					Accelerator: "CmdOrCtrl+2",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, func() { a.SetViewIndex(1) }) },
				},
				{
					Label:       "显示 / 隐藏侧边栏",
					Accelerator: "CmdOrCtrl+\\",
					Click:       func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, a.ToggleSidebar) },
				},
				{Type: mygo.MenuItemSeparator},
				{
					Label: "外观：跟随系统",
					Click: func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, func() { a.SetThemeMode(ThemeSystem) }) },
				},
				{
					Label: "外观：浅色模式",
					Click: func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, func() { a.SetThemeMode(ThemeLight) }) },
				},
				{
					Label: "外观：深色模式",
					Click: func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, func() { a.SetThemeMode(ThemeDark) }) },
				},
				{Type: mygo.MenuItemSeparator},
				{Role: mygo.RoleToggleFullScreen},
			},
		},
		{Role: mygo.RoleWindowMenu},
		{
			Label: "帮助",
			Submenu: []*mygo.MenuItem{
				{
					Label: "快捷键与使用说明",
					Click: func(*mygo.MenuItem, *mygo.Window) { postUI(a.uiCtx, func() { a.helpOpen.Set(true) }) },
				},
			},
		},
	}))
}
