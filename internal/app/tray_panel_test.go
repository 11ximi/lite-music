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
	show := trayRow(t, p, "show")
	if show.Label != T("Show window") || show.OnClick == nil {
		t.Fatalf("show row wrong: %+v", show)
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

	lyrics := trayRow(t, p, "desktop-lyrics")
	if !lyrics.Switch || lyrics.Checked {
		t.Fatalf("lyrics switch wrong: %+v", lyrics)
	}

	// 歌词开启后开关状态同步；锁定操作已移出托盘。
	a.pl.Cue([]music.Track{{ID: "t1", Source: "fake", Name: "Song A"}})
	a.settings.DesktopLyrics = true
	a.settings.DesktopLyricsLocked = true
	p = a.trayPanelModel()
	if row := trayRow(t, p, "desktop-lyrics"); !row.Checked {
		t.Fatalf("lyrics switch should be checked: %+v", row)
	}
	for _, sec := range p.Sections {
		for _, row := range sec.Rows {
			if row.Key == "lyrics-lock" {
				t.Fatal("lyrics lock should stay out of the tray panel")
			}
		}
	}
	if row := trayRow(t, p, "settings"); row.Label != T("Settings…") {
		t.Fatalf("settings row wrong: %+v", row)
	}
	if row := trayRow(t, p, "quit"); row.Label != T("Quit") {
		t.Fatalf("quit row wrong: %+v", row)
	}
}
