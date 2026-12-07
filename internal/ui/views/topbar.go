package views

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
)

// TopBar renders the application header with file actions, mode switcher, and engine status.
func TopBar(c *ui.Context, ctrl *app.Controller) {
	th := c.Theme()
	st := ctrl.State

	ui.Row(c).Padding(10, 14).Gap(10).Background(th.Surface).Children(func() {
		ui.Text(c, "MetaScope · 观元").FontSize(16).Bold().TextColor(th.Text)

		ui.Box(c).Width(8)

		if ui.Button(c, "打开文件").Clicked() {
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:   ctrl.Win,
					Title:    "选择图片或视频文件",
					Multiple: true,
				})
				if err == nil && len(paths) > 0 {
					ctrl.OpenFiles(paths)
				}
			}()
		}

		if ui.Button(c, "打开文件夹").Clicked() {
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:    ctrl.Win,
					Title:     "选择要扫描的文件夹",
					Directory: true,
				})
				if err == nil && len(paths) > 0 {
					ctrl.OpenFiles(paths)
				}
			}()
		}

		ui.Box(c).Grow(1)

		if ui.Segmented(c, &st.Mode, "检视", "对比 Diff", "批量扫描").Label("视图模式").Changed() {
			if st.Mode == app.ModeDiff {
				st.RecomputeDiff()
			}
		}

		ui.Box(c).Grow(1)

		ui.Badge(c, ctrl.EngineBadgeText())

		if ui.Button(c, "设置").Clicked() {
			st.SettingsOpen = true
		}
	})
	ui.Divider(c)
}
