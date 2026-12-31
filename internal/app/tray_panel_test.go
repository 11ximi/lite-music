package app

import (
	"testing"

	"github.com/egoist/mygo"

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
	open := trayRow(t, p, "open")
	if open.Label != Tf("Open %s", mygo.App.Name()) || open.OnClick == nil {
		t.Fatalf("open row wrong: %+v", open)
	}
	if len(newTestApp().trayPanelModel().Sections) == 0 {
		t.Fatal("panel without a track should still carry action rows")
	}

	// 喜欢行按当前状态只显示一个动作词，不把两种状态写在同一标签里。
	if row := trayRow(t, p, "like"); row.Label != T("Like") {
		t.Fatalf("unliked row label = %q, want %q", row.Label, T("Like"))
	}
	if a.library.liked == nil {
		a.library.liked = map[string]bool{}
	}
	a.library.liked["t1"] = true
	if row := trayRow(t, a.trayPanelModel(), "like"); row.Label != T("Unlike") || !row.Checked {
		t.Fatalf("liked row wrong: %+v", row)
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
