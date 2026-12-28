package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	kitsetup "github.com/11ximi/lite-kit/setup"
	"github.com/11ximi/lite-ui/appkit"
	_ "github.com/11ximi/lite-ui/e2e"
	"github.com/11ximi/lite-ui/setupui"
	"github.com/egoist/mygo"

	"github.com/11ximi/lite-music/internal/app"
	"github.com/11ximi/lite-music/internal/setup"
)

func setupCLIConfig(sys kitsetup.System) appkit.SetupCLIConfig {
	setup.SetVersion(app.Version())
	return appkit.SetupCLIConfig{
		KitConfig: setup.Config(),
		System:    sys,
		BuildUI: func(opts kitsetup.Options, eng *kitsetup.Engine) setupui.Config {
			return app.BuildSetupUIConfig(opts, eng)
		},
	}
}

func main() {
	// 内部程序名为 LiteMusic；运行时显示名与数据目录使用带空格的 Lite Music，
	// 与 LiteWsl / "Lite WSL" 的命名方式一致。开发构建保留 " Dev" 后缀以隔离数据。
	name := "Lite Music"
	if strings.HasSuffix(mygo.App.Name(), " Dev") {
		name += " Dev"
	}
	mygo.App.SetName(name)
	// 安装器与卸载器只在显式参数下进入，正常启动不承担任何额外开销。
	// 安装目录里的 Uninstall.exe 是主程序副本，按文件名直接进入卸载界面。
	args := os.Args[1:]
	if handled, exitCode, err := appkit.HandleSetupCLI(context.Background(), os.Args[0], args, setupCLIConfig(nil)); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(exitCode)
		}
		return
	}
	if err := app.RunWithOptions(app.RunOptions{Minimized: appkit.HasMinimizedFlag(args)}); err != nil {
		log.Fatal(err)
	}
}
