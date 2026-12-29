package swift

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/reader"
)

type DatasetRow struct {
	DatasetID        string
	ObsID            string
	DataVersion      string
	IsStackedImage   string
	FieldFlag        string
	RA               string
	Decl             string
	L                string
	B                string
	ImageSize        string
	ExposureUsed     string
	StartTime_UTC    string
	StopTime_UTC     string
	OriginalExposure string
	StartTime_MET    string
	StopTime_MET     string
	MidTime_MET      string
	MidTime_TDB      string
	MidTime_MJD      string
}

var ErrUnknownDataset = errors.New("unknown dataset")

type DatasetIndex struct {
	mjds map[string]float64
}

func LoadDatasetIndex(r reader.Reader[DatasetRow]) (idx *DatasetIndex, err error) {
	defer func() {
		closeErr := r.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("closing datasets reader: %w", closeErr)
		}
	}()

	index := &DatasetIndex{mjds: make(map[string]float64)}
	for {
		rows, readErr := r.ReadBatch()
		for _, row := range rows {
			datasetID := strings.TrimSpace(row.DatasetID)
			if datasetID == "" {
				return nil, fmt.Errorf("loading datasets: missing DatasetID")
			}
			mjd, err := parseDatasetMJD(row.MidTime_MJD)
			if err != nil {
				return nil, fmt.Errorf("loading dataset %q: %w", datasetID, err)
			}
			if existing, ok := index.mjds[datasetID]; ok {
				if existing != mjd {
					return nil, fmt.Errorf("loading datasets: conflicting MidTime_MJD for DatasetID %q", datasetID)
				}
				continue
			}
			index.mjds[datasetID] = mjd
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, fmt.Errorf("reading datasets: %w", readErr)
		}
	}

	return index, nil
}

func (i *DatasetIndex) MJD(datasetID string) (float64, error) {
	mjd, ok := i.mjds[strings.TrimSpace(datasetID)]
	if !ok {
		return 0, fmt.Errorf("%w %q", ErrUnknownDataset, datasetID)
	}
	return mjd, nil
}

func parseDatasetMJD(value string) (float64, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return 0, fmt.Errorf("missing MidTime_MJD")
	}
	mjd, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid MidTime_MJD %q: %w", value, err)
	}
	if math.IsNaN(mjd) || math.IsInf(mjd, 0) {
		return 0, fmt.Errorf("invalid MidTime_MJD %q", value)
	}
	return mjd, nil
}
