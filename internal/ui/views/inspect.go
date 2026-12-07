package views

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"metascope/internal/app"
	"metascope/internal/core/export"
	"metascope/internal/model"
	"metascope/internal/platform"
)

// InspectView renders the main single-file inspection workspace with 5 tabs.
func InspectView(c *ui.Context, ctrl *app.Controller) {
	th := c.Theme()
	st := ctrl.State
	cur := st.Current()

	if cur == nil {
		ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Center().Gap(10).Padding(32).Children(func() {
			ui.Text(c, "MetaScope · 观元 — 图片与视频元数据检视台").FontSize(20).Bold().TextColor(th.Text)
			ui.Text(c, "直接拖拽图片、视频或整个文件夹到此窗口，支持 EXIF / IPTC / XMP / 视频流 / AI 生图参数解析与无损隐私脱敏。").FontSize(13).TextColor(th.TextMuted)
			if ui.PrimaryButton(c, "选择图片或视频文件").Clicked() {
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
		})
		return
	}

	ui.Column(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Padding(14).Gap(10).Children(func() {
		// File title bar
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, cur.FileName).FontSize(16).Bold().SingleLine().TruncateMiddle().Grow(1)
			if ui.Button(c, "在文件夹中显示").Clicked() {
				p := cur.FilePath
				go func() { mygo.Shell.ShowItemInFolder(p) }()
			}
			if ui.Button(c, "导出 JSON").Clicked() {
				ctrl.ExportCurrentJSON()
			}
			if ui.PrimaryButton(c, "一键脱敏导出").Clicked() {
				st.InspectTab = app.TabPrivacy
				ctrl.CleanCurrent()
			}
		})

		// Tabs
		aiTabLabel := "AI 参数"
		if cur.AI != nil {
			aiTabLabel = "AI 参数 ●"
		}
		privTabLabel := "隐私与脱敏"
		if cur.Privacy.HasRisk {
			privTabLabel = fmt.Sprintf("隐私与脱敏 (%d)", len(cur.Privacy.Findings))
		}
		ui.Tabs(c, &st.InspectTab, "概览", "全部字段", aiTabLabel, privTabLabel, "原始 JSON")

		// Tab content
		switch st.InspectTab {
		case app.TabOverview:
			renderOverviewTab(c, ctrl, cur)
		case app.TabAllTags:
			renderAllTagsTab(c, ctrl, cur)
		case app.TabAI:
			renderAITab(c, ctrl, cur)
		case app.TabPrivacy:
			renderPrivacyTab(c, ctrl, cur)
		case app.TabRaw:
			renderRawTab(c, ctrl, cur)
		}
	})
}

func renderOverviewTab(c *ui.Context, ctrl *app.Controller, cur *model.MediaMetadata) {
	th := c.Theme()
	ui.Scroll(c).Grow(1).MinHeight(0).Clip().Children(func() {
		ui.Column(c).Gap(12).Children(func() {
			// Privacy alert banner if GPS detected
			if cur.Summary.HasGPS {
				ui.Row(c).Background(th.Surface).Border(1, th.Warning).Radius(8).Padding(10, 12).Gap(10).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "检测到 GPS 精确地理位置信息").FontSize(13).Bold().TextColor(th.Warning)
						ui.Text(c, fmt.Sprintf("坐标: %.6f, %.6f（分享前建议脱敏导出）", cur.Summary.Latitude, cur.Summary.Longitude)).FontSize(12).TextColor(th.TextMuted)
					})
					if ui.Button(c, "外部地图查看").Clicked() {
						url := platform.MapURL(cur.Summary.Latitude, cur.Summary.Longitude, ctrl.State.Config.MapProvider)
						go func() { _ = mygo.Shell.OpenExternal(url) }()
					}
					if ui.PrimaryButton(c, "立即脱敏").Clicked() {
						ctrl.CleanCurrent()
					}
				})
			}

			// Core info cards
			ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(12).Gap(6).Children(func() {
				ui.Text(c, "基础概览").FontSize(14).Bold()
				kvLine(c, "文件路径", cur.FilePath)
				kvLine(c, "格式 / 类型", fmt.Sprintf("%s (%s)", cur.Format, cur.MediaType))
				if cur.Summary.Width > 0 && cur.Summary.Height > 0 {
					kvLine(c, "分辨率", fmt.Sprintf("%d × %d", cur.Summary.Width, cur.Summary.Height))
				}
				if cur.Summary.TakenAt != "" {
					kvLine(c, "拍摄 / 创建时间", cur.Summary.TakenAt)
				}
				if cur.Summary.CameraMake != "" || cur.Summary.CameraModel != "" {
					kvLine(c, "相机设备", cur.Summary.CameraMake+" "+cur.Summary.CameraModel)
				}
				if cur.Summary.LensModel != "" {
					kvLine(c, "镜头型号", cur.Summary.LensModel)
				}
				if exp := cur.Summary.ExposureSummary(); exp != "" {
					kvLine(c, "曝光参数", exp)
				}
				if cur.Summary.VideoCodec != "" {
					kvLine(c, "视频编码", cur.Summary.VideoCodec)
				}
				if cur.Summary.AudioCodec != "" {
					kvLine(c, "音频编码", cur.Summary.AudioCodec)
				}
				if cur.Summary.DurationSec > 0 {
					kvLine(c, "时长", fmt.Sprintf("%.2f 秒", cur.Summary.DurationSec))
				}
				if cur.Summary.ColorProfile != "" {
					kvLine(c, "色彩配置", cur.Summary.ColorProfile)
				}
				kvLine(c, "解析引擎", fmt.Sprintf("%s（共 %d 项字段）", cur.EngineSource, cur.TotalEntries()))
			})

			if cur.AI != nil {
				ui.Row(c).Background(th.Surface).Border(1, th.Accent).Radius(8).Padding(10, 12).Gap(10).Children(func() {
					ui.Column(c).Grow(1).Gap(2).Children(func() {
						ui.Text(c, "检测到 AI 生图元数据 ("+cur.AI.Source+")").FontSize(13).Bold().TextColor(th.Accent)
						if cur.AI.Model != "" {
							ui.Text(c, "模型: "+cur.AI.Model).FontSize(12).TextColor(th.TextMuted)
						}
					})
					if ui.Button(c, "查看 AI 参数").Clicked() {
						ctrl.State.InspectTab = app.TabAI
					}
				})
			}

			if len(cur.Warnings) > 0 {
				ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(10, 12).Gap(4).Children(func() {
					ui.Text(c, "解析提示").FontSize(13).Bold().TextColor(th.TextMuted)
					for _, w := range cur.Warnings {
						ui.Text(c, "• "+w).FontSize(12).TextColor(th.TextMuted)
					}
				})
			}
		})
	})
}

func renderAllTagsTab(c *ui.Context, ctrl *app.Controller, cur *model.MediaMetadata) {
	th := c.Theme()
	st := ctrl.State

	ui.Row(c).Gap(10).Children(func() {
		ui.SearchField(c, &st.SearchQuery).Label("搜索元数据字段或值").Grow(1)
		ui.Checkbox(c, &st.ShowRawValue, "显示原始值")
	})

	groups := st.FilteredGroups()
	if len(groups) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, "未匹配到符合条件的元数据字段").FontSize(13).TextColor(th.TextMuted)
		})
		return
	}

	ui.Scroll(c).Grow(1).MinHeight(0).Clip().Children(func() {
		ui.Column(c).Gap(8).Children(func() {
			for _, g := range groups {
				open := st.GroupOpen[g.ID]
				label := fmt.Sprintf("%s (%d)", g.Name, len(g.Entries))
				ui.Collapsible(c, label, &open, func() {
					ui.Column(c).Gap(2).Padding(4, 0).Children(func() {
						for _, e := range g.Entries {
							val := e.Value
							if st.ShowRawValue && e.RawValue != "" {
								val = e.RawValue
							}
							ui.Row(c).Background(th.Surface).Radius(4).Padding(5, 8).Gap(8).Children(func() {
								keyColor := th.TextMuted
								if e.PrivacyRisk {
									keyColor = th.Warning
								}
								ui.Text(c, e.Key).Width(200).FontSize(12).Bold().TextColor(keyColor).SingleLine().TruncateMiddle()
								ui.Text(c, val).Grow(1).FontSize(12).TextColor(th.Text).Selectable()
								if ui.Button(c, "复制").Clicked() {
									copyVal := val
									go func() { mygo.Clipboard.WriteText(copyVal) }()
									st.StatusText = "已复制字段 " + e.Key
								}
							})
						}
					})
				})
				st.GroupOpen[g.ID] = open
			}
		})
	})
}

func renderAITab(c *ui.Context, ctrl *app.Controller, cur *model.MediaMetadata) {
	th := c.Theme()
	st := ctrl.State

	if cur.AI == nil {
		ui.Column(c).Grow(1).Center().Gap(6).Children(func() {
			ui.Text(c, "当前文件未检测到 AI 生图元数据").FontSize(14).Bold().TextColor(th.TextMuted)
			ui.Text(c, "支持自动解析 SD WebUI / Forge、ComfyUI、NovelAI、Midjourney 与 InvokeAI 生成参数。").FontSize(12).TextColor(th.TextMuted)
		})
		return
	}

	ai := cur.AI
	ui.Scroll(c).Grow(1).MinHeight(0).Clip().Children(func() {
		ui.Column(c).Gap(12).Children(func() {
			// Header & quick copy buttons
			ui.Row(c).Gap(8).Children(func() {
				ui.Badge(c, "来源: "+ai.Source)
				if ai.Model != "" {
					ui.Badge(c, "模型: "+ai.Model)
				}
				if ai.NodeCount > 0 {
					ui.Badge(c, fmt.Sprintf("%d 节点", ai.NodeCount))
				}
				ui.Box(c).Grow(1)
				if ai.PositivePrompt != "" {
					if ui.Button(c, "复制正向词").Clicked() {
						txt := ai.PositivePrompt
						go func() { mygo.Clipboard.WriteText(txt) }()
						st.StatusText = "已复制 Positive Prompt"
					}
				}
				if ai.RawWorkflow != "" {
					if ui.PrimaryButton(c, "导出 Workflow JSON").Clicked() {
						ctrl.ExportComfyWorkflow()
					}
				}
			})

			// Prompts
			if ai.PositivePrompt != "" {
				ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(10).Gap(4).Children(func() {
					ui.Text(c, "Positive Prompt (正向提示词)").FontSize(12).Bold().TextColor(th.Accent)
					ui.Text(c, ai.PositivePrompt).FontSize(12).Selectable()
				})
			}
			if ai.NegativePrompt != "" {
				ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(10).Gap(4).Children(func() {
					ui.Text(c, "Negative Prompt (负向提示词)").FontSize(12).Bold().TextColor(th.Danger)
					ui.Text(c, ai.NegativePrompt).FontSize(12).Selectable()
				})
			}

			// Core sampling params
			ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(10).Gap(4).Children(func() {
				ui.Text(c, "生成参数").FontSize(13).Bold()
				if ai.Seed != "" {
					kvLine(c, "Seed", ai.Seed)
				}
				if ai.Steps != "" {
					kvLine(c, "Steps", ai.Steps)
				}
				if ai.Sampler != "" {
					kvLine(c, "Sampler", ai.Sampler)
				}
				if ai.Scheduler != "" {
					kvLine(c, "Scheduler", ai.Scheduler)
				}
				if ai.CFGScale != "" {
					kvLine(c, "CFG Scale", ai.CFGScale)
				}
				if ai.Size != "" {
					kvLine(c, "Size", ai.Size)
				}
				for _, lora := range ai.LoRAs {
					kvLine(c, "LoRA", fmt.Sprintf("%s (weight: %s)", lora.Name, lora.Weight))
				}
			})
		})
	})
}

func renderPrivacyTab(c *ui.Context, ctrl *app.Controller, cur *model.MediaMetadata) {
	th := c.Theme()
	st := ctrl.State

	ui.Scroll(c).Grow(1).MinHeight(0).Clip().Children(func() {
		ui.Column(c).Gap(12).Children(func() {
			// Clean action card
			ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(12).Gap(8).Children(func() {
				ui.Text(c, "无损隐私脱敏导出").FontSize(14).Bold()
				ui.Text(c, "默认采用非破坏性方式在原文件同目录生成 *_clean 副本；JPEG/PNG 零重编码透传像素数据。").FontSize(12).TextColor(th.TextMuted)

				ui.Row(c).Gap(14).Children(func() {
					ui.Checkbox(c, &st.CleanKeepICC, "保留色彩配置 (ICC Profile)")
					ui.Checkbox(c, &st.CleanOverwrite, "覆盖原文件（谨慎）")
					if st.CleanOverwrite {
						ui.Checkbox(c, &st.CleanBackup, "覆盖前生成 .bak 备份")
					}
				})

				ui.Row(c).Gap(8).Children(func() {
					if ui.PrimaryButton(c, "执行隐私脱敏").Clicked() {
						ctrl.CleanCurrent()
					}
					if st.LastCleanReport != "" {
						ui.Text(c, st.LastCleanReport).FontSize(12).TextColor(th.Success)
					}
				})
			})

			// Risk findings list
			ui.Column(c).Background(th.Surface).Border(1, th.Border).Radius(8).Padding(12).Gap(6).Children(func() {
				if !cur.Privacy.HasRisk {
					ui.Text(c, "隐私体检通过：未检测到明显敏感元数据（GPS / 序列号 / 路径）。").FontSize(13).TextColor(th.Success)
				} else {
					ui.Text(c, fmt.Sprintf("检测到 %d 项潜在隐私字段", len(cur.Privacy.Findings))).FontSize(14).Bold().TextColor(th.Warning)
					for _, f := range cur.Privacy.Findings {
						ui.Row(c).Background(th.Background).Radius(6).Padding(6, 8).Gap(8).Children(func() {
							ui.Badge(c, string(f.Severity))
							ui.Text(c, f.Key).Width(160).FontSize(12).Bold()
							ui.Column(c).Grow(1).Gap(2).Children(func() {
								ui.Text(c, f.Value).FontSize(12).Selectable()
								ui.Text(c, f.Reason).FontSize(11).TextColor(th.TextMuted)
							})
						})
					}
				}
			})
		})
	})
}

func renderRawTab(c *ui.Context, ctrl *app.Controller, cur *model.MediaMetadata) {
	th := c.Theme()
	st := ctrl.State

	if st.RawJSONPath != cur.FilePath || st.RawJSONCache == "" {
		if b, err := export.ToJSON(cur); err == nil {
			st.RawJSONCache = string(b)
			st.RawJSONPath = cur.FilePath
		}
	}

	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, "完整结构化 JSON 输出").FontSize(13).Bold().Grow(1)
		if ui.Button(c, "复制全部 JSON").Clicked() {
			txt := st.RawJSONCache
			go func() { mygo.Clipboard.WriteText(txt) }()
			st.StatusText = "已复制完整 JSON 到剪贴板"
		}
	})

	ui.Scroll(c).Grow(1).MinHeight(0).Clip().Background(th.Surface).Radius(8).Border(1, th.Border).Children(func() {
		ui.Column(c).Padding(10).Children(func() {
			ui.Text(c, st.RawJSONCache).FontSize(12).Selectable()
		})
	})
}

func kvLine(c *ui.Context, k, v string) {
	th := c.Theme()
	ui.Row(c).Gap(8).Children(func() {
		ui.Text(c, k).Width(140).FontSize(12).TextColor(th.TextMuted)
		ui.Text(c, v).Grow(1).FontSize(12).TextColor(th.Text).Selectable()
	})
}
