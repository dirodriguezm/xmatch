package swift

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/dirodriguezm/xmatch/service/internal/actor"
	"github.com/dirodriguezm/xmatch/service/internal/repository"
)

var ErrMissingLSXPSID = errors.New("missing LSXPS_ID")

type DetectionIndexer struct {
	datasets *DatasetIndex
	writer   *actor.Actor[repository.SwiftDetection]
}

func NewDetectionIndexer(
	datasets *DatasetIndex,
	writer *actor.Actor[repository.SwiftDetection],
) *DetectionIndexer {
	return &DetectionIndexer{
		datasets: datasets,
		writer:   writer,
	}
}

func (i *DetectionIndexer) Index(
	_ *actor.Actor[DetectionRow],
	msg actor.Message[DetectionRow],
) {
	slog.Debug("Detection Indexer Received Message")
	if msg.Error != nil {
		i.writer.Send(actor.Message[repository.SwiftDetection]{Error: msg.Error})
		return
	}

	outputBatch := make([]repository.SwiftDetection, 0, len(msg.Rows))
	for idx := range msg.Rows {
		row := msg.Rows[idx]
		detection, err := i.convertToDetection(row)
		if err != nil {
			switch {
			case errors.Is(err, ErrUnknownDataset):
				slog.Debug("Skipping Swift detection with unknown dataset",
					"detection_id", row.DetectionID,
					"dataset_id", row.DatasetID,
				)
				continue
			case errors.Is(err, ErrMissingLSXPSID):
				slog.Debug("Skipping Swift detection without LSXPS_ID",
					"detection_id", row.DetectionID,
					"dataset_id", row.DatasetID,
				)
				continue
			}
			i.writer.Send(actor.Message[repository.SwiftDetection]{Error: err})
			return
		}
		outputBatch = append(outputBatch, detection)
	}

	if len(outputBatch) == 0 {
		slog.Debug("Detection Indexer has no rows to send")
		return
	}
	slog.Debug("Detection Indexer sending message", "len", len(outputBatch))
	i.writer.Send(actor.Message[repository.SwiftDetection]{Rows: outputBatch})
	msg.Rows = nil
}

func (i *DetectionIndexer) convertToDetection(
	row DetectionRow,
) (repository.SwiftDetection, error) {
	if row.DetectionID == "" {
		return repository.SwiftDetection{}, fmt.Errorf("missing DetectionID")
	}
	if row.LSXPS_ID == "" {
		return repository.SwiftDetection{}, fmt.Errorf("%w for detection %q", ErrMissingLSXPSID, row.DetectionID)
	}
	if row.DatasetID == "" {
		return repository.SwiftDetection{}, fmt.Errorf("missing DatasetID for detection %q", row.DetectionID)
	}
	if row.Band < 0 || row.Band > 3 {
		return repository.SwiftDetection{}, fmt.Errorf("invalid Band %d for detection %q: must be between 0 and 3", row.Band, row.DetectionID)
	}

	mjd, err := i.datasets.MJD(row.DatasetID)
	if err != nil {
		return repository.SwiftDetection{}, fmt.Errorf("converting detection %q: %w", row.DetectionID, err)
	}

	return repository.SwiftDetection{
		DetectionID:           row.DetectionID,
		DatasetID:             row.DatasetID,
		ObsID:                 row.ObsID,
		LsxpsID:               row.LSXPS_ID,
		Band:                  row.Band,
		CorrectedExposure:     row.CorrectedExposure,
		Ra:                    row.RA,
		RaPos:                 row.RA_pos,
		RaNeg:                 row.RA_neg,
		Decl:                  row.Decl,
		DeclPos:               row.Decl_pos,
		DeclNeg:               row.Decl_neg,
		NearestNeighbour:      row.NearestNeighbour,
		DetFlag:               row.DetFlag,
		OpticalLoadingWarning: row.OpticalLoadingWarning,
		StrayLightWarning:     row.StrayLightWarning,
		Snr:                   row.SNR,
		CtsInPsfFit:           row.CtsInPSFFit,
		BgRateInPsfFit:        row.BGRateInPSFFit,
		Rate:                  row.Rate,
		RatePos:               row.Rate_pos,
		RateNeg:               row.Rate_neg,
		CtsInRate:             row.CtsInRate,
		Mjd:                   mjd,
	}, nil
}
