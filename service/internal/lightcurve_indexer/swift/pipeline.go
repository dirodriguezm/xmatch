package swift

import (
	"context"
	"fmt"
	"strings"

	"github.com/dirodriguezm/xmatch/service/internal/actor"
	"github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/reader"
	csvreader "github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/reader/csv"
	"github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/source"
	sqlite_writer "github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/writer/sqlite"
	"github.com/dirodriguezm/xmatch/service/internal/config"
	"github.com/dirodriguezm/xmatch/service/internal/repository"
)

func Run(
	ctx context.Context,
	cfg config.LightcurveIndexerConfig,
	repo *repository.Queries,
) error {
	datasetsReader, err := newDatasetReader(cfg)
	if err != nil {
		return fmt.Errorf("building datasets reader: %w", err)
	}

	datasets, err := LoadDatasetIndex(datasetsReader)
	if err != nil {
		return fmt.Errorf("loading dataset index: %w", err)
	}

	writer := sqlite_writer.New[repository.SwiftDetection](ctx, repo)
	writerActor := actor.New("detection writer", cfg.ChannelSize, writer.Write, writer.Stop, ctx)

	indexer := NewDetectionIndexer(datasets, writerActor)
	indexerActor := actor.New("detection indexer", cfg.ChannelSize, indexer.Index, func(*actor.Actor[DetectionRow]) {
		writerActor.Stop()
	}, ctx)

	detectionsReader, err := newDetectionReader(cfg, indexerActor)
	if err != nil {
		return fmt.Errorf("building detections reader: %w", err)
	}

	writerActor.Start()
	indexerActor.Start()

	detectionsReader.Read()
	indexerActor.Stop()
	writerActor.Stop()

	if err := detectionsReader.Close(); err != nil {
		return fmt.Errorf("closing detections reader: %w", err)
	}

	return nil
}

func newDatasetReader(
	cfg config.LightcurveIndexerConfig,
) (reader.Reader[DatasetRow], error) {
	src, err := newSource(cfg.Swift.DatasetsURL, cfg)
	if err != nil {
		return nil, err
	}
	return csvreader.NewCsvReader(
		src,
		csvreader.WithHeader[DatasetRow](cfg.Reader.Header),
		csvreader.WithFirstLineHeader[DatasetRow](cfg.Reader.FirstLineHeader),
		csvreader.WithComment[DatasetRow](cfg.Reader.Comment),
		csvreader.WithCsvBatchSize[DatasetRow](cfg.Reader.BatchSize),
	)
}

func newDetectionReader(
	cfg config.LightcurveIndexerConfig,
	indexer *actor.Actor[DetectionRow],
) (reader.SourceReader[DetectionRow], error) {
	src, err := newSource(cfg.Source.URL, cfg)
	if err != nil {
		return reader.SourceReader[DetectionRow]{}, err
	}
	csvReader, err := csvreader.NewCsvReader(
		src,
		csvreader.WithHeader[DetectionRow](cfg.Reader.Header),
		csvreader.WithFirstLineHeader[DetectionRow](cfg.Reader.FirstLineHeader),
		csvreader.WithComment[DetectionRow](cfg.Reader.Comment),
		csvreader.WithCsvBatchSize[DetectionRow](cfg.Reader.BatchSize),
	)
	if err != nil {
		return reader.SourceReader[DetectionRow]{}, err
	}
	return reader.SourceReader[DetectionRow]{
		Reader:    csvReader,
		BatchSize: cfg.Reader.BatchSize,
		Receivers: []*actor.Actor[DetectionRow]{indexer},
	}, nil
}

func newSource(url string, cfg config.LightcurveIndexerConfig) (*source.Source, error) {
	sourceType := cfg.Source.Type
	if strings.TrimSpace(sourceType) == "" {
		sourceType = "csv"
	}
	return source.NewSource(config.SourceConfig{
		Url:         url,
		Type:        sourceType,
		CatalogName: cfg.Source.CatalogName,
	})
}
