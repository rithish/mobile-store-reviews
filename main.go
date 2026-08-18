package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"git.redbus.com/platforms/mobile-store-reviews/internal/api"
	"git.redbus.com/platforms/mobile-store-reviews/internal/config"
	"git.redbus.com/platforms/mobile-store-reviews/internal/ingest"
	ingestfactory "git.redbus.com/platforms/mobile-store-reviews/internal/ingest/factory"
	"git.redbus.com/platforms/mobile-store-reviews/internal/store"
	analyticsfactory "git.redbus.com/platforms/mobile-store-reviews/internal/analytics/factory"
	notifyfactory "git.redbus.com/platforms/mobile-store-reviews/internal/notify/factory"
	reportfactory "git.redbus.com/platforms/mobile-store-reviews/internal/report/factory"
	tagfactory "git.redbus.com/platforms/mobile-store-reviews/internal/tagging/factory"
)

func main() {
	configPath := flag.String("config", "config.toml", "path to config file")
	install := flag.Bool("install", false, "create the database schema and exit")
	upgrade := flag.Bool("upgrade", false, "apply pending migrations and exit")
	syncNow := flag.Bool("sync", false, "fetch reviews once and exit")
	backfill := flag.Bool("backfill", false, "fetch historical reviews and exit")
	tagNow := flag.Bool("tag", false, "tag untagged reviews and exit")
	retag := flag.Bool("retag", false, "re-tag all reviews (clears auto tags) and exit")
	analyze := flag.Bool("analyze", false, "rebuild daily metrics and detect trends, then exit")
	notifyNow := flag.Bool("notify", false, "send alerts for pending active trends, then exit")
	pipeline := flag.Bool("pipeline", false, "run sync, tag, analyze, and notify in sequence, then exit")
	reportNow := flag.Bool("report", false, "generate weekly digest report (and email if SMTP configured), then exit")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	st, err := store.Open(cfg.Database.Path)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer st.Close()

	ctx := context.Background()

	if *install || *upgrade {
		if err := st.Migrate(ctx); err != nil {
			log.Fatalf("migrate: %v", err)
		}
		action := "upgrade"
		if *install {
			action = "install"
		}
		fmt.Printf("%s complete: schema up to date at %s\n", action, cfg.Database.Path)
		return
	}

	if err := st.Migrate(ctx); err != nil {
		log.Fatalf("migrate on startup: %v", err)
	}

	if *syncNow || *backfill {
		sources, err := ingestfactory.NewSourcesFromConfig(cfg)
		if err != nil {
			log.Fatalf("sources: %v", err)
		}
		delay, err := time.ParseDuration(cfg.Ingest.RequestDelay)
		if err != nil {
			log.Fatalf("parse request_delay: %v", err)
		}
		svc := ingest.NewService(st, sources, delay, cfg.Ingest.BackfillMonths)
		if *backfill {
			result, err := svc.Backfill(ctx)
			if err != nil {
				log.Fatalf("backfill: %v", err)
			}
			fmt.Printf("backfill complete: fetched=%d upserted=%d\n", result.Fetched, result.Upserted)
		} else {
			result, err := svc.Sync(ctx, ingest.SyncOptions{})
			if err != nil {
				log.Fatalf("sync: %v", err)
			}
			fmt.Printf("sync complete: fetched=%d upserted=%d\n", result.Fetched, result.Upserted)
		}
		return
	}

	if *tagNow || *retag {
		svc, err := tagfactory.NewServiceFromConfig(cfg, st)
		if err != nil {
			log.Fatalf("tagging setup: %v", err)
		}
		var n int
		if *retag {
			n, err = svc.Retag(ctx)
		} else {
			n, err = svc.TagPending(ctx)
		}
		if err != nil {
			log.Fatalf("tagging: %v", err)
		}
		fmt.Printf("tagging complete: %d reviews tagged\n", n)
		return
	}

	if *analyze {
		svc := analyticsfactory.NewServiceFromConfig(cfg, st)
		result, err := svc.Analyze(ctx)
		if err != nil {
			log.Fatalf("analyze: %v", err)
		}
		fmt.Printf("analyze complete: metric_rows=%d spikes_detected=%d new_active=%d resolved=%d\n",
			result.MetricRows, result.SpikesDetected, result.SpikesActive, result.SpikesResolved)
		if result.SpikesDetected == 0 {
			fmt.Println("no trends written: no type/theme series exceeded thresholds (see [analytics] in config.toml)")
		}
		if sent, err := runNotify(ctx, cfg, st); err != nil {
			log.Fatalf("notify: %v", err)
		} else if sent > 0 {
			fmt.Printf("alerts sent: %d\n", sent)
		}
		return
	}

	if *reportNow {
		id, err := reportfactory.NewServiceFromConfig(cfg, st).Generate(ctx)
		if err != nil {
			log.Fatalf("report: %v", err)
		}
		fmt.Printf("report complete: id=%d (view at %s/reports)\n", id, cfg.Notify.DashboardURL)
		return
	}

	if *pipeline {
		runPipeline(ctx, cfg, st)
		return
	}

	if *notifyNow {
		sent, err := runNotify(ctx, cfg, st)
		if err != nil {
			log.Fatalf("notify: %v", err)
		}
		fmt.Printf("notify complete: %d alerts sent\n", sent)
		return
	}

	handler := api.NewRouter(st, api.Options{
		AppName:           config.ResolveAppName(cfg.App),
		GooglePlayPackage: cfg.App.GooglePlayPackage,
		AppStoreSlug:      cfg.App.AppStoreSlug,
		AppStoreID:        cfg.App.AppStoreID,
		AppStoreCountry:   cfg.App.AppStoreCountry,
	})
	log.Printf("listening on http://%s", cfg.Server.Address)
	if err := http.ListenAndServe(cfg.Server.Address, handler); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func runNotify(ctx context.Context, cfg *config.Config, st *store.Store) (int, error) {
	return notifyfactory.NewServiceFromConfig(cfg, st).SendPending(ctx)
}

func runPipeline(ctx context.Context, cfg *config.Config, st *store.Store) {
	sources, err := ingestfactory.NewSourcesFromConfig(cfg)
	if err != nil {
		log.Fatalf("pipeline sources: %v", err)
	}
	delay, err := time.ParseDuration(cfg.Ingest.RequestDelay)
	if err != nil {
		log.Fatalf("pipeline request_delay: %v", err)
	}
	ingestSvc := ingest.NewService(st, sources, delay, cfg.Ingest.BackfillMonths)
	syncResult, err := ingestSvc.Sync(ctx, ingest.SyncOptions{})
	if err != nil {
		log.Fatalf("pipeline sync: %v", err)
	}
	fmt.Printf("pipeline sync: fetched=%d upserted=%d\n", syncResult.Fetched, syncResult.Upserted)

	tagSvc, err := tagfactory.NewServiceFromConfig(cfg, st)
	if err != nil {
		log.Fatalf("pipeline tagging setup: %v", err)
	}
	tagged, err := tagSvc.TagPending(ctx)
	if err != nil {
		log.Fatalf("pipeline tag: %v", err)
	}
	fmt.Printf("pipeline tag: %d reviews tagged\n", tagged)

	analyzeSvc := analyticsfactory.NewServiceFromConfig(cfg, st)
	result, err := analyzeSvc.Analyze(ctx)
	if err != nil {
		log.Fatalf("pipeline analyze: %v", err)
	}
	fmt.Printf("pipeline analyze: metric_rows=%d spikes_detected=%d new_active=%d resolved=%d\n",
		result.MetricRows, result.SpikesDetected, result.SpikesActive, result.SpikesResolved)

	sent, err := runNotify(ctx, cfg, st)
	if err != nil {
		log.Fatalf("pipeline notify: %v", err)
	}
	fmt.Printf("pipeline notify: %d alerts sent\n", sent)
	fmt.Println("pipeline complete")
}
