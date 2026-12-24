package main

import (
	"context"
	"log"
	"runtime"
	"sync"

	"github.com/YL404/xclip/internal/core"
	"github.com/YL404/xclip/internal/service"
	"github.com/YL404/xclip/internal/uiapp"
	"github.com/YL404/xclip/resources"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	root, err := core.LibraryRoot("")
	if err != nil {
		log.Fatal(err)
	}
	srv := service.NewRuntime(root)
	appUI := uiapp.New(uiapp.Options{
		Runtime:   srv,
		BrandIcon: resources.IconPNG,
	})
	appUI.ApplySavedTheme()

	var (
		winMu   sync.Mutex
		mainWin *mygo.Window
	)
	openMainWindow := func() {
		winMu.Lock()
		if mainWin != nil {
			win := mainWin
			winMu.Unlock()
			win.Restore()
			win.Show()
			win.Focus()
			return
		}
		winMu.Unlock()

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:                "XClip",
			Width:                1440,
			Height:               920,
			MinWidth:             960,
			MinHeight:            640,
			StateKey:             "main",
			Hidden:               true,
			BackgroundColor:      "light-dark(#f6f7f9, #141518)",
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 14, Y: 18},
			Vibrancy:             mygo.VibrancySidebar,
			Content:              ui.View(appUI.View),
		})
		appUI.AttachWindow(win)
		winMu.Lock()
		mainWin = win
		winMu.Unlock()

		win.OnReadyToShow(win.Show)
		win.OnClosed(func() {
			winMu.Lock()
			if mainWin == win {
				mainWin = nil
				appUI.AttachWindow(nil)
			}
			winMu.Unlock()
		})
	}

	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		openMainWindow()
	})
	mygo.App.OnWindowAllClosed(func() {
		if runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			openMainWindow()
		}
	})

	watch, stopWatch := context.WithCancel(context.Background())
	defer stopWatch()
	mygo.App.WhenReady(func() {
		appUI.InstallAppMenu()
		go srv.Watch(watch)
		openMainWindow()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	stopWatch()
	srv.Close()
}
