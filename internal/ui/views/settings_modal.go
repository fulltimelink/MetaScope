package views

import (
	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
)

// SettingsModal renders the application settings overlay for L2 engine paths and preferences.
func SettingsModal(c *ui.Context, ctrl *app.Controller) {
	th := c.Theme()
	st := ctrl.State

	ui.Modal(c, &st.SettingsOpen, func() {
		ui.Column(c).Width(480).Background(th.Background).Radius(10).Border(1, th.Border).Padding(18).Gap(12).Children(func() {
			ui.Text(c, "MetaScope 设置").FontSize(16).Bold()

			ui.Divider(c)

			// Engine mode
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "解析引擎策略").FontSize(13).Bold()
				modeIdx := 0
				if st.Config.EngineMode == "builtin_only" {
					modeIdx = 1
				}
				if ui.Segmented(c, &modeIdx, "自动 (纯 Go + 可选 L2)", "仅纯 Go (零外部依赖)").Label("引擎模式").Changed() {
					if modeIdx == 0 {
						st.Config.EngineMode = "auto"
					} else {
						st.Config.EngineMode = "builtin_only"
					}
				}
			})

			// Custom L2 tool paths
			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "ExifTool 可执行文件路径（留空则自动从 PATH 探测）").FontSize(12).TextColor(th.TextMuted)
				ui.TextInput(c, &st.Config.ExifToolPath)
				if ctrl.Router.Tools.ExifToolPath != "" {
					ui.Text(c, "当前已检测到: "+ctrl.Router.Tools.ExifToolPath).FontSize(11).TextColor(th.Success)
				} else {
					ui.Text(c, "未检测到 ExifTool（仍可使用 L1 纯 Go 引擎解析主流格式）").FontSize(11).TextColor(th.TextMuted)
				}
			})

			ui.Column(c).Gap(4).Children(func() {
				ui.Text(c, "FFprobe 可执行文件路径（留空则自动从 PATH 探测）").FontSize(12).TextColor(th.TextMuted)
				ui.TextInput(c, &st.Config.FFprobePath)
			})

			// Map provider
			ui.Column(c).Gap(6).Children(func() {
				ui.Text(c, "外部 GPS 地图服务").FontSize(13).Bold()
				mapIdx := 0
				switch st.Config.MapProvider {
				case "google":
					mapIdx = 1
				case "amap":
					mapIdx = 2
				}
				if ui.Segmented(c, &mapIdx, "OpenStreetMap", "Google Maps", "高德地图").Label("地图服务").Changed() {
					switch mapIdx {
					case 1:
						st.Config.MapProvider = "google"
					case 2:
						st.Config.MapProvider = "amap"
					default:
						st.Config.MapProvider = "osm"
					}
				}
			})

			ui.Checkbox(c, &st.Config.KeepICC, "脱敏时默认保留色彩配置 (ICC Profile)")

			ui.Divider(c)

			ui.Row(c).Gap(8).Children(func() {
				ui.Box(c).Grow(1)
				if ui.Button(c, "取消").Clicked() {
					st.SettingsOpen = false
				}
				if ui.PrimaryButton(c, "保存并应用").Clicked() {
					ctrl.ApplyConfig(st.Config)
					st.SettingsOpen = false
				}
			})
		})
	})
}
