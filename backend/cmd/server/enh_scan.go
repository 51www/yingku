package main

import (
	"context"
	"sync"
	"time"

	"github.com/nianzhibai/91/backend/internal/applog"
	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
)

var enhScrapeInFlight sync.Map

// queueEnhanceScrapeAfterScan starts a best-effort background scrape for the
// drive that just finished scanning. It never blocks the scan pipeline.
func (a *App) queueEnhanceScrapeAfterScan(driveID string) {
	if a == nil || a.cat == nil || a.cfg == nil || driveID == "" {
		return
	}
	if !a.cfg.Enhance.Enabled || !a.cfg.Enhance.AutoScrapeOnScan {
		return
	}
	if _, loaded := enhScrapeInFlight.LoadOrStore(driveID, struct{}{}); loaded {
		return
	}
	go func() {
		defer enhScrapeInFlight.Delete(driveID)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		raw, err := a.cat.EnhConfigAll(ctx)
		if err != nil {
			applog.Warn(ctx, "read enhancement settings after scan failed", err, "component", applog.ComponentScan, "driveId", driveID)
			return
		}
		values := enh.Parse(raw)
		if values.TMDBAPIKey == "" {
			return
		}
		sources, err := a.cat.EnhScrapeSources(ctx, "pending", "", 100)
		if err != nil {
			applog.Warn(ctx, "list enhancement scrape sources after scan failed", err, "component", applog.ComponentScan, "driveId", driveID)
			return
		}
		filtered := make([]catalog.EnhVideoSource, 0, len(sources))
		for _, src := range sources {
			if src.DriveID == driveID {
				filtered = append(filtered, src)
			}
		}
		if len(filtered) == 0 {
			return
		}
		client := enh.NewTMDBClient(values.TMDBAPIKey, values.TMDBAPIBase, values.TMDBLanguage, values.TMDBQPSLimit)
		scraper := &enh.Scraper{Catalog: a.cat, TMDB: client, Douban: enh.NewDoubanClient(), MinScore: values.ScrapeMinScore, Concurrency: a.cfg.Enhance.WorkerConcurrency}
		results := scraper.ScrapeBatch(ctx, filtered)
		applog.Info(ctx, "enhancement scrape after scan finished", "component", applog.ComponentScan, "driveId", driveID, "summary", enh.FormatScrapeSummary(results))
	}()
}