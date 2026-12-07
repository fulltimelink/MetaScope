package views

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
	"metascope/internal/model"
)

// BatchView renders the folder-wide batch table with filters, progress, and CSV export.
func BatchView(c *ui.Context, ctrl *app.Controller) {
	th := c.Theme()
	st := ctrl.State

	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Padding(14).Gap(10).Children(func() {
		// Action bar
		ui.Row(c).Gap(10).Children(func() {
			if ui.PrimaryButton(c, "选择文件夹扫描").Clicked() {
				go func() {
					paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
						Parent:    ctrl.Win,
						Title:     "选择要批量扫描的目录",
						Directory: true,
					})
					if err == nil && len(paths) > 0 {
						ctrl.OpenFiles(paths)
					}
				}()
			}

			ui.Segmented(c, &st.BatchFilterMode, "全部", "含 GPS", "含 AI 参数", "视频").Label("批量筛选")

			ui.Box(c).Grow(1)

			if st.BatchProgress.Running {
				if ui.Button(c, "取消扫描").Clicked() {
					ctrl.CancelBatchScan()
				}
			}

			if len(st.Items) > 0 {
				if ui.Button(c, "导出 CSV 报表").Clicked() {
					ctrl.ExportBatchCSV()
				}
			}
		})

		// Progress bar when scanning
		if st.BatchProgress.Running && st.BatchProgress.Total > 0 {
			pct := float64(st.BatchProgress.Completed) / float64(st.BatchProgress.Total)
			ui.Row(c).Gap(8).Children(func() {
				ui.Progress(c, pct).Grow(1)
				ui.Text(c, fmt.Sprintf("%d / %d", st.BatchProgress.Completed, st.BatchProgress.Total)).FontSize(12).TextColor(th.TextMuted)
			})
		}

		if len(st.Items) == 0 {
			ui.Column(c).Grow(1).Center().Gap(6).Children(func() {
				ui.Text(c, "批量扫描工作台").FontSize(18).Bold()
				ui.Text(c, "拖入文件夹或点击上方按钮递归扫描图片与视频，快速排查 GPS 隐私风险与 AI 参数并导出 CSV 报表。").FontSize(13).TextColor(th.TextMuted)
			})
			return
		}

		// Table header
		ui.Row(c).Background(th.Surface).Radius(6).Padding(6, 10).Gap(8).Children(func() {
			ui.Text(c, "文件名").Grow(2).FontSize(12).Bold()
			ui.Text(c, "格式").Width(68).FontSize(12).Bold()
			ui.Text(c, "分辨率").Width(96).FontSize(12).Bold()
			ui.Text(c, "相机 / 编码").Grow(1).FontSize(12).Bold()
			ui.Text(c, "标记").Width(100).FontSize(12).Bold()
			ui.Text(c, "操作").Width(64).FontSize(12).Bold()
		})

		// Table rows
		ui.Scroll(c).Grow(1).MinHeight(0).Clip().Children(func() {
			ui.Column(c).Gap(3).Children(func() {
				for idx, item := range st.Items {
					if !matchBatchFilter(item, st.BatchFilterMode) {
						continue
					}
					dim := "-"
					if item.Summary.Width > 0 && item.Summary.Height > 0 {
						dim = fmt.Sprintf("%d×%d", item.Summary.Width, item.Summary.Height)
					}
					dev := item.Summary.CameraModel
					if dev == "" {
						dev = item.Summary.VideoCodec
					}
					if dev == "" {
						dev = "-"
					}

					ui.Row(c).Background(th.Surface).Radius(4).Padding(5, 10).Gap(8).Children(func() {
						ui.Text(c, item.FileName).Grow(2).FontSize(12).SingleLine().TruncateMiddle()
						ui.Text(c, item.Format).Width(68).FontSize(12).TextColor(th.TextMuted)
						ui.Text(c, dim).Width(96).FontSize(12).TextColor(th.TextMuted)
						ui.Text(c, dev).Grow(1).FontSize(12).SingleLine().TruncateMiddle().TextColor(th.TextMuted)
						ui.Row(c).Width(100).Gap(4).Children(func() {
							if item.Summary.HasGPS {
								ui.Badge(c, "GPS")
							}
							if item.AI != nil {
								ui.Badge(c, "AI")
							}
						})
						if ui.Button(c, "检视").Clicked() {
							ctrl.SelectItem(idx)
							st.Mode = app.ModeInspect
						}
					})
				}
			})
		})
	})
}

func matchBatchFilter(m *model.MediaMetadata, mode int) bool {
	switch mode {
	case 1:
		return m.Summary.HasGPS
	case 2:
		return m.AI != nil
	case 3:
		return m.MediaType == model.MediaTypeVideo
	default:
		return true
	}
}
