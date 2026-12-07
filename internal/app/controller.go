package app

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"metascope/internal/core/engine"
	"metascope/internal/core/export"
	"metascope/internal/core/privacy"
	"metascope/internal/model"
	"metascope/internal/platform"
)

// Controller coordinates background tasks and thread-safe UI updates via win.Update.
type Controller struct {
	State  *AppState
	Router *engine.Router
	Thumbs *ThumbnailCache
	Win    *mygo.Window

	mu         sync.Mutex
	scanCancel context.CancelFunc
}

// NewController creates a Controller with loaded Config and Engine Router.
func NewController() *Controller {
	cfg := LoadConfig()
	return &Controller{
		State:  NewAppState(cfg),
		Router: engine.NewRouter(cfg.EngineMode, cfg.ExifToolPath, cfg.FFprobePath),
		Thumbs: NewThumbnailCache(64),
	}
}

// BindWindow attaches the MyGo Window so background goroutines can call Win.Update.
func (c *Controller) BindWindow(w *mygo.Window) {
	c.Win = w
}

func (c *Controller) updateUI(fn func()) {
	if c.Win != nil {
		c.Win.Update(fn)
	} else {
		fn()
	}
}

// EngineBadgeText returns a concise status label for the top bar.
func (c *Controller) EngineBadgeText() string {
	if c.Router.Mode == "builtin_only" {
		return "引擎: 纯 Go (L1)"
	}
	if c.Router.Tools.ExifToolPath != "" {
		return "引擎: Go + ExifTool"
	}
	return "引擎: 纯 Go (L1)"
}

// OpenFiles loads one or more files or directories dropped/selected by the user.
func (c *Controller) OpenFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	go func() {
		var files []string
		for _, p := range paths {
			st, err := os.Stat(p)
			if err != nil {
				continue
			}
			if st.IsDir() {
				_ = filepath.WalkDir(p, func(fp string, d fs.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return nil
					}
					if engine.IsSupportedMediaExt(fp) {
						files = append(files, fp)
					}
					return nil
				})
			} else {
				files = append(files, p)
			}
		}
		if len(files) == 0 {
			c.updateUI(func() {
				c.State.StatusText = "未找到可支持的图片或视频文件"
			})
			return
		}
		if len(files) == 1 {
			c.loadSingleFile(files[0], true)
			return
		}
		c.loadBatchFiles(files)
	}()
}

func (c *Controller) loadSingleFile(path string, selectIt bool) {
	meta, err := c.Router.ParseL1(path)
	if err != nil {
		c.updateUI(func() {
			c.State.StatusText = fmt.Sprintf("解析失败: %s (%v)", filepath.Base(path), err)
		})
		return
	}

	c.updateUI(func() {
		idx := c.upsertItem(meta)
		if selectIt {
			c.State.SelectedIdx = idx
			c.State.RawJSONCache = ""
			c.State.RawJSONPath = ""
			c.State.LastCleanReport = ""
			for _, g := range meta.Groups {
				if _, exists := c.State.GroupOpen[g.ID]; !exists {
					c.State.GroupOpen[g.ID] = true
				}
			}
		}
		c.State.StatusText = fmt.Sprintf("已加载 %s · %d 项字段 · 耗时 %s (%s)",
			meta.FileName, meta.TotalEntries(), meta.ParseDuration.Round(time.Millisecond), meta.EngineSource)
		if len(c.State.Items) >= 2 {
			c.State.RecomputeDiff()
		}
	})

	// Async thumbnail decode for image files
	if meta.MediaType == model.MediaTypeImage {
		c.loadThumbnailAsync(meta.FilePath, meta.Summary.Orientation)
	}

	// Optional L2 enrichment in background
	if c.Router.Mode != "builtin_only" && c.Router.Tools.ExifToolPath != "" {
		go func(m *model.MediaMetadata) {
			enriched, ok := c.Router.EnrichL2(context.Background(), m)
			if !ok {
				return
			}
			c.updateUI(func() {
				c.upsertItem(enriched)
				if cur := c.State.Current(); cur != nil && cur.FilePath == enriched.FilePath {
					c.State.RawJSONCache = ""
					c.State.StatusText = fmt.Sprintf("已增强 %s · %d 项字段 (Go + ExifTool)", enriched.FileName, enriched.TotalEntries())
				}
				if len(c.State.Items) >= 2 {
					c.State.RecomputeDiff()
				}
			})
		}(meta)
	}
}

func (c *Controller) loadBatchFiles(files []string) {
	c.mu.Lock()
	if c.scanCancel != nil {
		c.scanCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.scanCancel = cancel
	c.mu.Unlock()

	total := len(files)
	c.updateUI(func() {
		c.State.BatchProgress = model.BatchProgress{
			Running: true,
			Total:   total,
		}
		c.State.StatusText = fmt.Sprintf("正在批量扫描 %d 个文件...", total)
	})

	workers := runtime.NumCPU()
	if workers > 8 {
		workers = 8
	}
	if workers < 2 {
		workers = 2
	}

	jobs := make(chan string, total)
	for _, f := range files {
		jobs <- f
	}
	close(jobs)

	var (
		batchMu   sync.Mutex
		pending   []*model.MediaMetadata
		completed int
		failed    int
	)

	flush := func() {
		batchMu.Lock()
		chunk := pending
		pending = nil
		comp := completed
		fail := failed
		batchMu.Unlock()

		if len(chunk) == 0 && comp < total {
			return
		}
		c.updateUI(func() {
			for _, m := range chunk {
				idx := c.upsertItem(m)
				if c.State.SelectedIdx < 0 {
					c.State.SelectedIdx = idx
				}
				for _, g := range m.Groups {
					if _, exists := c.State.GroupOpen[g.ID]; !exists {
						c.State.GroupOpen[g.ID] = true
					}
				}
			}
			c.State.BatchProgress.Completed = comp
			c.State.BatchProgress.Failed = fail
			c.State.StatusText = fmt.Sprintf("扫描进度 %d / %d (失败 %d)", comp, total, fail)
		})
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	doneTick := make(chan struct{})
	go func() {
		defer close(doneTick)
		for {
			select {
			case <-ticker.C:
				flush()
			case <-ctx.Done():
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for fp := range jobs {
				if ctx.Err() != nil {
					return
				}
				meta, err := c.Router.ParseL1(fp)
				batchMu.Lock()
				completed++
				if err != nil {
					failed++
				} else {
					pending = append(pending, meta)
				}
				batchMu.Unlock()
			}
		}()
	}

	wg.Wait()
	ticker.Stop()
	cancel()
	<-doneTick
	flush()

	c.updateUI(func() {
		c.State.BatchProgress.Running = false
		if len(c.State.Items) >= 2 {
			c.State.RecomputeDiff()
		}
		c.State.StatusText = fmt.Sprintf("批量扫描完成 · 共加载 %d 个文件 (失败 %d)", len(c.State.Items), failed)
		if cur := c.State.Current(); cur != nil && cur.MediaType == model.MediaTypeImage {
			go c.loadThumbnailAsync(cur.FilePath, cur.Summary.Orientation)
		}
	})
}

// CancelBatchScan aborts an ongoing directory scan.
func (c *Controller) CancelBatchScan() {
	c.mu.Lock()
	if c.scanCancel != nil {
		c.scanCancel()
	}
	c.mu.Unlock()
}

// SelectItem selects an item in the sidebar and lazily loads its thumbnail.
func (c *Controller) SelectItem(idx int) {
	if idx < 0 || idx >= len(c.State.Items) {
		return
	}
	c.State.SelectedIdx = idx
	c.State.RawJSONCache = ""
	c.State.RawJSONPath = ""
	c.State.LastCleanReport = ""
	cur := c.State.Items[idx]
	if cur.MediaType == model.MediaTypeImage {
		if _, ok := c.State.Thumbnails[cur.FilePath]; !ok {
			go c.loadThumbnailAsync(cur.FilePath, cur.Summary.Orientation)
		}
	}
}

func (c *Controller) loadThumbnailAsync(path string, orientation int) {
	if bmp := c.Thumbs.Get(path); bmp != nil {
		c.updateUI(func() {
			c.State.Thumbnails[path] = bmp
		})
		return
	}
	bmp, err := DecodeThumbnail(path, 520, orientation)
	if err != nil || bmp == nil {
		return
	}
	c.Thumbs.Put(path, bmp)
	c.updateUI(func() {
		c.State.Thumbnails[path] = bmp
	})
}

func (c *Controller) upsertItem(meta *model.MediaMetadata) int {
	for i, existing := range c.State.Items {
		if existing.FilePath == meta.FilePath {
			c.State.Items[i] = meta
			return i
		}
	}
	c.State.Items = append(c.State.Items, meta)
	return len(c.State.Items) - 1
}

// CleanCurrent strips metadata from the currently selected file asynchronously.
func (c *Controller) CleanCurrent() {
	cur := c.State.Current()
	if cur == nil {
		return
	}
	opts := model.CleanOptions{
		Preset:          c.State.CleanPreset,
		KeepICC:         c.State.CleanKeepICC,
		KeepOrientation: true,
		Overwrite:       c.State.CleanOverwrite,
		CreateBackup:    c.State.CleanBackup,
	}
	srcPath := cur.FilePath

	go func() {
		res, err := privacy.CleanFile(srcPath, opts)
		if err != nil {
			c.updateUI(func() {
				c.State.LastCleanReport = "脱敏失败: " + err.Error()
				c.State.StatusText = c.State.LastCleanReport
			})
			return
		}
		msg := fmt.Sprintf("脱敏成功: 已移除 %d 个元数据块 → %s", res.RemovedTags, filepath.Base(res.OutputPath))
		c.updateUI(func() {
			c.State.LastCleanReport = msg
			c.State.StatusText = msg
		})
		// Re-parse cleaned output so user can immediately verify
		c.loadSingleFile(res.OutputPath, false)
	}()
}

// ExportCurrentJSON prompts a save dialog and exports the current file's metadata as JSON.
func (c *Controller) ExportCurrentJSON() {
	cur := c.State.Current()
	if cur == nil {
		return
	}
	go func(m *model.MediaMetadata) {
		outPath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      c.Win,
			Title:       "导出元数据为 JSON",
			DefaultPath: m.FileName + ".metadata.json",
		})
		if err != nil || outPath == "" {
			return
		}
		data, err := export.ToJSON(m)
		if err != nil {
			return
		}
		if err := platform.WriteFileAtomic(outPath, data, false); err != nil {
			c.updateUI(func() { c.State.StatusText = "导出失败: " + err.Error() })
			return
		}
		c.updateUI(func() { c.State.StatusText = "已导出 JSON → " + filepath.Base(outPath) })
	}(cur)
}

// ExportBatchCSV exports all loaded items as an Excel-friendly UTF-8 BOM CSV file.
func (c *Controller) ExportBatchCSV() {
	items := append([]*model.MediaMetadata(nil), c.State.Items...)
	if len(items) == 0 {
		return
	}
	go func() {
		outPath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      c.Win,
			Title:       "批量导出元数据报表 (CSV)",
			DefaultPath: "metascope_report.csv",
		})
		if err != nil || outPath == "" {
			return
		}
		data, err := export.BatchToCSV(items)
		if err != nil {
			return
		}
		if err := platform.WriteFileAtomic(outPath, data, false); err != nil {
			c.updateUI(func() { c.State.StatusText = "导出 CSV 失败: " + err.Error() })
			return
		}
		c.updateUI(func() { c.State.StatusText = fmt.Sprintf("已导出 %d 条记录 → %s", len(items), filepath.Base(outPath)) })
	}()
}

// ExportComfyWorkflow saves the current AI ComfyUI workflow JSON to a file.
func (c *Controller) ExportComfyWorkflow() {
	cur := c.State.Current()
	if cur == nil || cur.AI == nil || cur.AI.RawWorkflow == "" {
		return
	}
	wf := cur.AI.RawWorkflow
	name := cur.FileName + "_workflow.json"
	go func() {
		outPath, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:      c.Win,
			Title:       "导出 ComfyUI 工作流 JSON",
			DefaultPath: name,
		})
		if err != nil || outPath == "" {
			return
		}
		if err := platform.WriteFileAtomic(outPath, []byte(wf), false); err != nil {
			c.updateUI(func() { c.State.StatusText = "导出工作流失败: " + err.Error() })
			return
		}
		c.updateUI(func() { c.State.StatusText = "已导出工作流 → " + filepath.Base(outPath) })
	}()
}

// ApplyConfig saves user settings and refreshes the Engine Router.
func (c *Controller) ApplyConfig(cfg Config) {
	c.State.Config = cfg
	c.State.CleanKeepICC = cfg.KeepICC
	c.Router = engine.NewRouter(cfg.EngineMode, cfg.ExifToolPath, cfg.FFprobePath)
	_ = SaveConfig(cfg)
	c.State.StatusText = "配置已保存 · " + c.EngineBadgeText()
}
