package main

import (
	"context"
	"log"
	"runtime"
	"sync"

	"github.com/YL404/xclip/internal/core"
	"github.com/YL404/xclip/internal/service"
	"github.com/egoist/mygo"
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
	mygo.Bind(srv.Library())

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
			Title: "XClip", Width: 1440, Height: 920,
			MinWidth: 960, MinHeight: 640, URL: "/",
			StateKey:             "main",
			Hidden:               true,
			BackgroundColor:      "light-dark(#f5f5f6, #161719)",
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 8, Y: 20},
		})
		winMu.Lock()
		mainWin = win
		winMu.Unlock()

		win.OnReadyToShow(win.Show)
		win.OnClosed(func() {
			winMu.Lock()
			if mainWin == win {
				mainWin = nil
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
	if err := mygo.Protocol.Handle("xclip-media", service.MediaHandler(srv)); err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		go srv.Watch(watch)
		openMainWindow()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	stopWatch()
	srv.Close()
}
