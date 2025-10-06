package ui

import (
	_ "embed"
	"log"

	"github.com/getlantern/systray"
	"github.com/pioruner/kortex/manager"
)

//go:embed assets/icon.ico
var iconData []byte

func RunTray(mgr *manager.Manager, onExit func()) {
	systray.Run(func() { onReady(mgr) }, onExit)
}

func onReady(mgr *manager.Manager) {
	systray.SetTitle("")
	systray.SetTooltip("Kortex — service running")
	systray.SetIcon(iconData)

	mStart := systray.AddMenuItem("Start", "Start devices polling")
	mStop := systray.AddMenuItem("Stop", "Stop all devices")
	mRestart := systray.AddMenuItem("Restart", "Restart all workers")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Exit", "Exit application")

	// Горутинa для обработки кликов
	go func() {
		for {
			select {
			case <-mStart.ClickedCh:
				log.Println("[Tray] Start requested")
				mgr.Start()
			case <-mStop.ClickedCh:
				log.Println("[Tray] Stop requested")
				mgr.Stop()
			case <-mRestart.ClickedCh:
				log.Println("[Tray] Restart requested")
				mgr.Restart()
			case <-mQuit.ClickedCh:
				log.Println("[Tray] Exit requested")
				mgr.Stop()
				systray.Quit()
				return
			}
		}
	}()
}
