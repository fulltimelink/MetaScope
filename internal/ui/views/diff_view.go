package views

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
	"metascope/internal/model"
)

// DiffView renders side-by-side metadata comparison for two loaded files.
func DiffView(c *ui.Context, ctrl *app.Controller) {
	th := c.Theme()
	st := ctrl.State

	if len(st.Items) < 2 {
		ui.Column(c).Grow(1).Center().Gap(8).Padding(32).Children(func() {
			ui.Text(c, "元数据对比 (Diff)").FontSize(18).Bold()
			ui.Text(c, "请至少加载 2 个媒体文件（可拖入多个文件），即可对比它们的 EXIF / 视频流 / AI 参数差异。").FontSize(13).TextColor(th.TextMuted)
		})
		return
	}

	if st.DiffResult == nil {
		st.RecomputeDiff()
	}

	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Padding(14).Gap(10).Children(func() {
		// Controls row
		ui.Row(c).Gap(10).Children(func() {
			ui.Text(c, "基准 A:").FontSize(12).Bold()
			if ui.Button(c, fmt.Sprintf("[%d] %s ▸", st.DiffIdxA+1, st.Items[st.DiffIdxA].FileName)).Clicked() {
				st.DiffIdxA = (st.DiffIdxA + 1) % len(st.Items)
				st.RecomputeDiff()
			}
			ui.Text(c, "对比 B:").FontSize(12).Bold()
			if ui.Button(c, fmt.Sprintf("[%d] %s ▸", st.DiffIdxB+1, st.Items[st.DiffIdxB].FileName)).Clicked() {
				st.DiffIdxB = (st.DiffIdxB + 1) % len(st.Items)
				st.RecomputeDiff()
			}
			ui.Box(c).Grow(1)
			if ui.Checkbox(c, &st.DiffOnlyChanges, "仅显示差异").Changed() {
				// Pure UI filter
			}
			if ui.Checkbox(c, &st.DiffIgnoreFile, "忽略文件属性").Changed() {
				st.RecomputeDiff()
			}
		})

		res := st.DiffResult
		if res == nil {
			return
		}

		// Summary bar
		ui.Row(c).Gap(8).Children(func() {
			ui.Badge(c, fmt.Sprintf("不同: %d", res.ModifiedCount))
			ui.Badge(c, fmt.Sprintf("仅 B 存在: %d", res.AddedCount))
			ui.Badge(c, fmt.Sprintf("仅 A 存在: %d", res.RemovedCount))
			ui.Badge(c, fmt.Sprintf("一致: %d", res.SameCount))
		})

		// Table header
		ui.Row(c).Background(th.Surface).Radius(6).Padding(6, 10).Gap(8).Children(func() {
			ui.Text(c, "分组 / 字段").Width(220).FontSize(12).Bold()
			ui.Text(c, "A: "+res.FileNames[0]).Grow(1).FontSize(12).Bold().SingleLine().TruncateMiddle()
			ui.Text(c, "B: "+res.FileNames[1]).Grow(1).FontSize(12).Bold().SingleLine().TruncateMiddle()
			ui.Text(c, "状态").Width(64).FontSize(12).Bold()
		})

		// Diff rows
		ui.Scroll(c).Grow(1).MinHeight(0).Clip().Children(func() {
			ui.Column(c).Gap(3).Children(func() {
				for _, row := range res.Rows {
					if st.DiffOnlyChanges && row.Status == model.DiffUnchanged {
						continue
					}
					statusColor := th.TextMuted
					statusLabel := "一致"
					switch row.Status {
					case model.DiffModified:
						statusColor = th.Warning
						statusLabel = "不同"
					case model.DiffAdded:
						statusColor = th.Success
						statusLabel = "仅 B"
					case model.DiffRemoved:
						statusColor = th.Danger
						statusLabel = "仅 A"
					}

					valA := row.Values[0]
					if !row.Present[0] {
						valA = "(缺失)"
					}
					valB := row.Values[1]
					if !row.Present[1] {
						valB = "(缺失)"
					}

					ui.Row(c).Background(th.Surface).Radius(4).Padding(5, 10).Gap(8).Children(func() {
						ui.Text(c, row.GroupID+" / "+row.Key).Width(220).FontSize(12).TextColor(th.TextMuted).SingleLine().TruncateMiddle()
						ui.Text(c, valA).Grow(1).FontSize(12).Selectable()
						ui.Text(c, valB).Grow(1).FontSize(12).Selectable()
						ui.Text(c, statusLabel).Width(64).FontSize(12).Bold().TextColor(statusColor)
					})
				}
			})
		})
	})
}
