package views

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
	"metascope/internal/model"
)

// Sidebar renders the media preview card, summary badges, and loaded file queue.
func Sidebar(c *ui.Context, ctrl *app.Controller) {
	th := c.Theme()
	st := ctrl.State
	cur := st.Current()

	ui.Column(c).Width(270).MinHeight(0).Clip().Background(th.Surface).Padding(12).Gap(10).Children(func() {
		// Preview box
		ui.Column(c).Background(th.Background).Radius(8).Border(1, th.Border).Padding(8).Gap(6).Children(func() {
			if cur == nil {
				ui.Column(c).Height(150).Center().Gap(4).Children(func() {
					ui.Text(c, "暂无文件").FontSize(14).Bold().TextColor(th.TextMuted)
					ui.Text(c, "拖入图片或视频开始解析").FontSize(12).TextColor(th.TextMuted)
				})
			} else {
				if bmp, ok := st.Thumbnails[cur.FilePath]; ok && bmp != nil {
					ui.Column(c).Height(160).Center().Children(func() {
						ui.Image(c, bmp).Size(220, 154)
					})
				} else {
					ui.Column(c).Height(120).Center().Gap(4).Children(func() {
						ui.Badge(c, cur.Format)
						if cur.MediaType == model.MediaTypeVideo {
							ui.Text(c, "视频媒体文件").FontSize(12).TextColor(th.TextMuted)
							if ui.Button(c, "系统播放器打开").Clicked() {
								p := cur.FilePath
								go func() { _ = mygo.Shell.OpenPath(p) }()
							}
						} else {
							ui.Text(c, "缩略图加载中或格式不支持预览").FontSize(11).TextColor(th.TextMuted)
						}
					})
				}

				// Compact summary under preview
				ui.Text(c, cur.FileName).FontSize(13).Bold().SingleLine().TruncateMiddle()
				sub := cur.Format
				if cur.Summary.Width > 0 && cur.Summary.Height > 0 {
					sub += fmt.Sprintf(" · %d×%d", cur.Summary.Width, cur.Summary.Height)
				}
				ui.Text(c, sub).FontSize(11).TextColor(th.TextMuted)

				if exp := cur.Summary.ExposureSummary(); exp != "" {
					ui.Text(c, exp).FontSize(11).TextColor(th.TextMuted)
				}
				if cur.Summary.VideoCodec != "" {
					vid := cur.Summary.VideoCodec
					if cur.Summary.FPS > 0 {
						vid += fmt.Sprintf(" · %.2f fps", cur.Summary.FPS)
					}
					ui.Text(c, vid).FontSize(11).TextColor(th.TextMuted)
				}
			}
		})

		// Queue header
		ui.Row(c).Gap(6).Children(func() {
			ui.Text(c, fmt.Sprintf("文件队列 (%d)", len(st.Items))).FontSize(12).Bold().TextColor(th.TextMuted)
			ui.Box(c).Grow(1)
			if len(st.Items) > 0 {
				if ui.Button(c, "清空").Clicked() {
					st.Items = nil
					st.SelectedIdx = -1
					st.DiffResult = nil
					st.StatusText = "已清空文件队列"
				}
			}
		})

		// Scrollable file list
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(4).Children(func() {
				for i, item := range st.Items {
					selected := i == st.SelectedIdx
					bg := th.Background
					if selected {
						bg = th.Accent
					}
					row := ui.Row(c).Background(bg).Radius(6).Padding(6, 8).Gap(6).Children(func() {
						txtColor := th.Text
						if selected {
							txtColor = th.AccentText
						}
						ui.Text(c, item.FileName).FontSize(12).SingleLine().TruncateMiddle().Grow(1).TextColor(txtColor)
						if item.AI != nil {
							ui.Badge(c, "AI")
						}
						if item.Summary.HasGPS {
							ui.Badge(c, "GPS")
						}
						if item.MediaType == model.MediaTypeVideo {
							ui.Badge(c, "VID")
						}
					})
					if row.Clicked() {
						ctrl.SelectItem(i)
					}
				}
			})
		})
	})
}
