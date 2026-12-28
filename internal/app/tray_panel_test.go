package app

import (
	"testing"

	"github.com/11ximi/lite-ui/trayui"

	"github.com/11ximi/lite-music/internal/music"
)

func trayRow(t *testing.T, p trayui.Panel, key string) trayui.Row {
	t.Helper()
	for _, sec := range p.Sections {
		for _, row := range sec.Rows {
			if row.Key == key {
				return row
			}
		}
	}
	t.Fatalf("tray panel row %q missing", key)
	return trayui.Row{}
}

func TestTrayPanelReflectsPlaybackAndLyrics(t *testing.T) {
	oldAvail := desktopLyricsAvailable
	desktopLyricsAvailable = func() bool { return true }
	defer func() { desktopLyricsAvailable = oldAvail }()

	a := newTestApp()
	a.pl.Cue([]music.Track{{
		ID:      "t1",
		Source:  "fake",
		Name:    "Song A",
		Artists: []music.Artist{{Name: "Artist B"}},
	}})
	a.pl.Hold(0)
	a.settings.DesktopLyrics = false
	a.settings.DesktopLyricsLocked = false

	p := a.trayPanelModel()
	if p.AppName == "" || p.Media == nil {
		t.Fatalf("panel missing header/media: %+v", p)
	}
	if p.Media.Title != "Song A" || p.Media.Subtitle != "Artist B" || p.Media.Empty || !p.Media.Playing {
		t.Fatalf("media block wrong: %+v", p.Media)
	}
	if p.Media.OnPrevious == nil || p.Media.OnPlayPause == nil || p.Media.OnNext == nil {
		t.Fatal("media transport callbacks missing")
	}
	open := trayRow(t, p, "open")
	if open.Label != Tf("Open %s", p.AppName) || open.OnClick == nil {
		t.Fatalf("open row wrong: %+v", open)
	}
	// 没有当前曲目时标题占位并禁用传输按钮。
	empty := newTestApp().trayPanelModel()
	if empty.Media == nil || !empty.Media.Empty || empty.Media.Title != T("Not Playing") {
		t.Fatalf("empty media block wrong: %+v", empty.Media)
	}

	// 桌面歌词关闭时锁定行禁用。
	lyrics := trayRow(t, p, "desktop-lyrics")
	if !lyrics.Switch || lyrics.Checked {
		t.Fatalf("lyrics switch wrong: %+v", lyrics)
	}
	lock := trayRow(t, p, "lyrics-lock")
	if lock.Label != T("Lock Desktop Lyrics") || !lock.Disabled {
		t.Fatalf("locked row wrong: %+v", lock)
	}

	// 歌词开启并锁定时，标签与状态同步。
	a.pl.Cue([]music.Track{{ID: "t1", Source: "fake", Name: "Song A"}})
	a.settings.DesktopLyrics = true
	a.settings.DesktopLyricsLocked = true
	p = a.trayPanelModel()
	if row := trayRow(t, p, "desktop-lyrics"); !row.Checked {
		t.Fatalf("lyrics switch should be checked: %+v", row)
	}
	if row := trayRow(t, p, "lyrics-lock"); row.Label != T("Unlock Desktop Lyrics") || row.Disabled {
		t.Fatalf("unlock row wrong: %+v", row)
	}
}
