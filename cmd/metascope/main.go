package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"metascope/assets"
	"metascope/internal/app"
	uiroot "metascope/internal/ui"
)

func main() {
	ctrl := app.NewController()

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:    "MetaScope - 观元 - 图片与视频元数据检视工具",
			Width:    1180,
			Height:   760,
			StateKey: "metascope-main",
			Content:  ui.View(uiroot.RootView(ctrl)),
		})
		win.SetMinimumSize(860, 560)
		_ = win.SetIcon(assets.AppIconPNG)
		ctrl.BindWindow(win)

		// Support launching with file paths via CLI arguments: metascope photo.jpg
		if len(os.Args) > 1 {
			ctrl.OpenFiles(os.Args[1:])
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
