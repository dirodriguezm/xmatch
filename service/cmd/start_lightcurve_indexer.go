package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/dirodriguezm/xmatch/service/internal/app"
	"github.com/dirodriguezm/xmatch/service/internal/lightcurve_indexer/swift"
	"github.com/dirodriguezm/xmatch/service/internal/repository"
)

func StartLightcurveIndexer(
	ctx context.Context,
	getenv func(string) string,
	stdout io.Writer,
) error {
	slog.Info("Starting lightcurve indexer")

	cfg, err := app.Config(getenv)
	if err != nil {
		return err
	}

	db, err := app.LightcurveIndexerDatabase(cfg)
	if err != nil {
		return err
	}
	defer func() {
		closeErr := db.Close()
		if closeErr != nil {
			slog.Error("error closing database", "err", closeErr)
		}
	}()

	repo := repository.New(db)
	srcCfg := cfg.LightcurveIndexer.Source
	switch strings.ToLower(srcCfg.CatalogName) {
	case "swift":
		return swift.Run(ctx, cfg.LightcurveIndexer, repo)
	default:
		return fmt.Errorf("unsupported lightcurve catalog: %s", srcCfg.CatalogName)
	}
}
