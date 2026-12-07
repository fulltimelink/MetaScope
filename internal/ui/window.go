package uiroot

import (
	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
	"metascope/internal/ui/views"
)

// RootView returns the top-level MyGo UI view function bound to ctrl.
func RootView(ctrl *app.Controller) func(c *ui.Context) {
	return func(c *ui.Context) {
		th := c.Theme()
		st := ctrl.State

		root := ui.Column(c).Fill().Background(th.Background).Children(func() {
			// Top toolbar
			views.TopBar(c, ctrl)

			// Main body: Left Sidebar + Right Workspace
			ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Clip().Children(func() {
				views.Sidebar(c, ctrl)
				ui.Divider(c)

				switch st.Mode {
				case app.ModeInspect:
					views.InspectView(c, ctrl)
				case app.ModeDiff:
					views.DiffView(c, ctrl)
				case app.ModeBatch:
					views.BatchView(c, ctrl)
				}
			})

			// Bottom status bar
			ui.Divider(c)
			ui.Row(c).Background(th.Surface).Padding(6, 14).Gap(10).Children(func() {
				ui.Text(c, st.StatusText).FontSize(12).TextColor(th.TextMuted).Grow(1).SingleLine().TruncateMiddle()
				ui.Text(c, "MetaScope · 观元 v1.0 · Pure Go (CGO_ENABLED=0)").FontSize(11).TextColor(th.TextMuted)
			})
		})

		// Global drag-and-drop file handler
		if files := root.DroppedFiles(); len(files) > 0 {
			ctrl.OpenFiles(files)
		}
		if root.FileDragOver() {
			st.StatusText = "释放鼠标以解析拖入的图片或视频文件..."
		}

		// Settings modal overlay
		views.SettingsModal(c, ctrl)
	}
}
