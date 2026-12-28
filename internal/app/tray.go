package app

import (
	_ "embed"
	"log"
	"runtime"

	"github.com/egoist/mygo"

	litetokens "github.com/11ximi/lite-ui/tokens"
	"github.com/11ximi/lite-ui/trayui"
)

// macOS 按设置显示菜单栏图标，Windows 和 Linux 固定显示托盘图标；图标存在时关闭窗口仍播放，点击图标可恢复窗口。

// macOS 模板图标使用透明底黑色唱片和唱针，15.6 点高、2 倍像素，供系统着色。
//
//go:embed tray/tray-template.png
var trayTemplate []byte

// 通知区域使用彩色应用图标。
//
//go:embed tray/tray.png
var trayColor []byte

// appIcons 提供 macOS 的 Dock 与菜单栏、仅 Dock、仅菜单栏三种位置。
var appIcons = []struct{ id, label string }{
	{"dock-and-menubar", N("Dock and Menu Bar")},
	{"dock", N("Dock Only")},
	{"menubar", N("Menu Bar Only")},
}

func showsTray(s settings) bool {
	return runtime.GOOS != "darwin" || s.AppIcon != "dock"
}

// 仅菜单栏模式通常隐藏 Dock 图标，窗口打开时恢复，以支持 Command-Tab 和应用菜单。
func activationPolicy(s settings, windowOpen bool) mygo.ActivationPolicy {
	if s.AppIcon == "menubar" && !windowOpen {
		return mygo.ActivationPolicyAccessory
	}
	return mygo.ActivationPolicyRegular
}

// windowOpen 包含显示或最小化的主窗口和设置窗口，不计灵动岛。
func (a *app) windowOpen() bool {
	return a.win != nil && (a.win.IsVisible() || a.win.IsMinimized())
}

// syncDock 按设置和窗口状态同步 Dock 图标。
func (a *app) syncDock() {
	if runtime.GOOS == "darwin" {
		mygo.App.SetActivationPolicy(activationPolicy(a.settings, a.windowOpen()))
	}
}

// changeAppIcon 应用用户选择的图标位置。
func (a *app) changeAppIcon() {
	a.syncDock()
	a.applyTray()
}

// applyTray 按设置添加或移除菜单栏或托盘图标。
func (a *app) applyTray() {
	switch show := showsTray(a.settings); {
	case show && a.tray == nil:
		icon, template := trayColor, false
		if runtime.GOOS == "darwin" {
			icon, template = trayTemplate, true
		}
		t, err := mygo.NewTray(mygo.TrayOptions{ID: "lite-music", Icon: icon, IconIsTemplate: template, ToolTip: mygo.App.Name()})
		if err != nil {
			log.Println("tray:", err)
			return
		}
		a.tray = t
		a.trayPanel = trayui.New(t, a.trayPanelModel, trayui.Options{
			Tokens: func(dark bool) litetokens.Tokens {
				return litetokens.ForMode(a.settings.Appearance, dark, a.settings.AccentColor)
			},
			Font:  interfaceFontStack(a.settings.InterfaceFont),
			Width: 304,
		})
		// Windows 左键打开窗口，右键打开共享 Arc 托盘面板；Linux 使用同一快照生成的原生菜单。
		t.OnClick(a.showMain)
		if runtime.GOOS == "linux" {
			t.SetMenu(a.trayPanel.Menu())
		} else {
			t.OnRightClick(a.trayPanel.Toggle)
		}
	case !show && a.tray != nil:
		if a.trayPanel != nil {
			a.trayPanel.Close()
			a.trayPanel = nil
		}
		a.tray.Destroy()
		a.tray = nil
	}
}

// refreshTray 在语言或托盘菜单状态变化后刷新 Linux 原生菜单；面板每次打开都会读取最新状态。
func (a *app) refreshTray() {
	if a.tray != nil && runtime.GOOS == "linux" && a.trayPanel != nil {
		a.tray.SetMenu(a.trayPanel.Menu())
	}
}

// trayPanelModel 返回共享 Arc 托盘面板的快照。
func (a *app) trayPanelModel() trayui.Panel {
	name := mygo.App.Name()
	tr := a.pl.Current()
	playing := a.pl.Playing()
	status := T("Not Playing")
	media := &trayui.Media{
		Title:         T("Not Playing"),
		Playing:       playing,
		Empty:         tr == nil,
		PreviousLabel: T("Previous"),
		PlayLabel:     T("Play/Pause"),
		PauseLabel:    T("Play/Pause"),
		NextLabel:     T("Next"),
		OnPrevious: func() {
			a.pl.Prev()
			a.redraw()
		},
		OnPlayPause: func() {
			a.pl.TogglePlay()
			a.redraw()
		},
		OnNext: func() {
			a.pl.Next()
			a.redraw()
		},
	}
	if tr != nil {
		status = T("Now Playing")
		media.Title = tr.Name
		media.Subtitle = tr.ArtistNames()
	}

	sections := []trayui.Section{{
		Rows: []trayui.Row{
			{Key: "open", Label: Tf("Open %s", name), OnClick: a.showMain},
		},
	}}

	var playbackRows []trayui.Row
	if tr != nil {
		lib := a.trackLib(tr)
		canLike := lib != nil && lib.canLike(tr)
		liked := canLike && a.isLiked(tr)
		playbackRows = append(playbackRows, trayui.Row{
			Key:      "like",
			Icon:     "heart",
			Label:    T("Like/Unlike"),
			Checked:  liked,
			Disabled: !canLike,
			OnClick: func() {
				a.likeCurrent()
				a.redraw()
			},
		})
	}
	if desktopLyricsAvailable() {
		lockLabel := T("Lock Desktop Lyrics")
		if a.settings.DesktopLyricsLocked {
			lockLabel = T("Unlock Desktop Lyrics")
		}
		playbackRows = append(playbackRows,
			trayui.Row{
				Key:     "desktop-lyrics",
				Label:   T("Show Desktop Lyrics"),
				Switch:  true,
				Checked: a.settings.DesktopLyrics,
				OnClick: func() { a.setDesktopLyrics(!a.settings.DesktopLyrics) },
			},
			trayui.Row{
				Key:      "lyrics-lock",
				Label:    lockLabel,
				Disabled: !a.settings.DesktopLyrics,
				OnClick:  func() { a.setDesktopLyricsLocked(!a.settings.DesktopLyricsLocked) },
			},
		)
	}
	if len(playbackRows) > 0 {
		sections = append(sections, trayui.Section{Rows: playbackRows})
	}
	sections = append(sections,
		trayui.Section{Rows: []trayui.Row{
			{Key: "settings", Icon: "settings", Label: T("Settings…"), OnClick: func() {
				mygo.App.Focus()
				a.openSettings()
			}},
		}},
		trayui.Section{Rows: []trayui.Row{
			{Key: "quit", Icon: "power", Label: Tf("Quit %s", name), OnClick: func() { mygo.App.Quit() }},
		}},
	)

	return trayui.Panel{
		AppName:  name,
		AppIcon:  trayColor,
		Status:   status,
		Media:    media,
		Sections: sections,
	}
}
