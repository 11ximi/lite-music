package main

import (
	"context"
	"testing"

	kitsetup "github.com/11ximi/lite-kit/setup"
	"github.com/11ximi/lite-ui/appkit"
	"github.com/11ximi/lite-ui/setupui"
)

func TestSetupCLIDispatchViaAppKit(t *testing.T) {
	handled, code, err := appkit.HandleSetupCLI(context.Background(), "LiteMusic.exe", []string{"--minimized"}, setupCLIConfig(nil))
	if handled || code != 0 || err != nil {
		t.Fatalf("normal minimized launch should pass through: handled=%v code=%d err=%v", handled, code, err)
	}
	if !appkit.HasMinimizedFlag([]string{"--minimized"}) {
		t.Fatal("expected --minimized to be detected")
	}

	var got setupui.Config
	cfg := setupCLIConfig(nil)
	cfg.RunWindow = func(c setupui.Config) error {
		got = c
		return nil
	}
	handled, code, err = appkit.HandleSetupCLI(context.Background(), "Uninstall.exe", []string{"--remove-user-data"}, cfg)
	if !handled || code != 0 || err != nil {
		t.Fatalf("Uninstall.exe dispatch failed: handled=%v code=%d err=%v", handled, code, err)
	}
	if got.Options.Mode != kitsetup.ModeUninstall || !got.Options.RemoveUserData || !got.UseHandOffUninstall {
		t.Fatalf("unexpected GUI uninstall config: mode=%v removeData=%v handoff=%v", got.Options.Mode, got.Options.RemoveUserData, got.UseHandOffUninstall)
	}
}
