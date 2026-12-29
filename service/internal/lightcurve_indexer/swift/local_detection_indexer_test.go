package swift

import (
	"context"
	"io"
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/actor"
	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/stretchr/testify/require"
)

func localSwiftTestDatasetIndex(t *testing.T) *DatasetIndex {
	t.Helper()
	r := &localDatasetStubReader{batches: []localDatasetBatch{
		{rows: []DatasetRow{
			{DatasetID: "1", MidTime_MJD: "53373.46414"},
			{DatasetID: "2", MidTime_MJD: "53374.5"},
		}, err: io.EOF},
	}}
	index, err := LoadDatasetIndex(r)
	require.NoError(t, err)
	return index
}

func localSwiftFullDetectionRow() DetectionRow {
	return DetectionRow{
		DetectionID:           "471",
		DatasetID:             "1",
		ObsID:                 "00046002005",
		LSXPS_ID:              "190601",
		Band:                  2,
		CorrectedExposure:     25838.5,
		RA:                    7.12212,
		RA_pos:                0.0005026,
		RA_neg:                -0.000517,
		Decl:                  -59.87799,
		Decl_pos:              0.0002413,
		Decl_neg:              -0.0002313,
		NearestNeighbour:      81.09,
		DetFlag:               2,
		OpticalLoadingWarning: 0.25,
		StrayLightWarning:     1,
		SNR:                   6.5,
		CtsInPSFFit:           82,
		BGRateInPSFFit:        7.537e-07,
		Rate:                  3.535e-03,
		Rate_pos:              4.546e-04,
		Rate_neg:              -6.223e-04,
		CtsInRate:             91,
	}
}

func TestLocalSwiftConvertToDetection(t *testing.T) {
	index := localSwiftTestDatasetIndex(t)
	indexer := NewDetectionIndexer(index, nil)

	detection, err := indexer.convertToDetection(localSwiftFullDetectionRow())
	require.NoError(t, err)

	require.Equal(t, repository.SwiftDetection{
		DetectionID:           "471",
		DatasetID:             "1",
		ObsID:                 "00046002005",
		LsxpsID:               "190601",
		Band:                  2,
		CorrectedExposure:     25838.5,
		Ra:                    7.12212,
		RaPos:                 0.0005026,
		RaNeg:                 -0.000517,
		Decl:                  -59.87799,
		DeclPos:               0.0002413,
		DeclNeg:               -0.0002313,
		NearestNeighbour:      81.09,
		DetFlag:               2,
		OpticalLoadingWarning: 0.25,
		StrayLightWarning:     1,
		Snr:                   6.5,
		CtsInPsfFit:           82,
		BgRateInPsfFit:        7.537e-07,
		Rate:                  3.535e-03,
		RatePos:               4.546e-04,
		RateNeg:               -6.223e-04,
		CtsInRate:             91,
		Mjd:                   53373.46414,
	}, detection)
}

func TestLocalSwiftConvertToDetectionErrors(t *testing.T) {
	index := localSwiftTestDatasetIndex(t)
	indexer := NewDetectionIndexer(index, nil)
	valid := DetectionRow{
		DetectionID: "471",
		DatasetID:   "1",
		LSXPS_ID:    "190601",
		Band:        0,
		Rate:        1.0,
		Rate_pos:    0.1,
		Rate_neg:    -0.1,
	}

	tests := []struct {
		name   string
		mutate func(*DetectionRow)
	}{
		{name: "missing detection id", mutate: func(r *DetectionRow) { r.DetectionID = "" }},
		{name: "missing object id", mutate: func(r *DetectionRow) { r.LSXPS_ID = "" }},
		{name: "missing dataset id", mutate: func(r *DetectionRow) { r.DatasetID = "" }},
		{name: "unknown dataset", mutate: func(r *DetectionRow) { r.DatasetID = "999" }},
		{name: "band too high", mutate: func(r *DetectionRow) { r.Band = 4 }},
		{name: "negative band", mutate: func(r *DetectionRow) { r.Band = -1 }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := valid
			tt.mutate(&row)
			_, err := indexer.convertToDetection(row)
			require.Error(t, err)
		})
	}
}

func TestLocalSwiftDetectionIndexerSkipsUnknownDatasets(t *testing.T) {
	ctx := t.Context()
	received := make(chan actor.Message[repository.SwiftDetection], 1)
	writer := actor.New("test-writer", 1, func(_ *actor.Actor[repository.SwiftDetection], msg actor.Message[repository.SwiftDetection]) {
		received <- msg
	}, nil, ctx)
	writer.Start()
	defer writer.Stop()

	indexer := NewDetectionIndexer(localSwiftTestDatasetIndex(t), writer)
	indexer.Index(nil, actor.Message[DetectionRow]{Rows: []DetectionRow{
		{DetectionID: "471", DatasetID: "1", LSXPS_ID: "190601", Band: 0},
		{DetectionID: "432", DatasetID: "6", LSXPS_ID: "190602", Band: 1},
		{DetectionID: "474", DatasetID: "1", LSXPS_ID: "", Band: 1},
	}})

	msg := <-received
	require.NoError(t, msg.Error)
	require.Len(t, msg.Rows, 1)
	require.Equal(t, "471", msg.Rows[0].DetectionID)
}

func TestLocalSwiftDetectionIndexerIgnoresBatchWithOnlyUnknownDatasets(t *testing.T) {
	ctx := t.Context()
	received := make(chan actor.Message[repository.SwiftDetection], 1)
	writer := actor.New("test-writer", 1, func(_ *actor.Actor[repository.SwiftDetection], msg actor.Message[repository.SwiftDetection]) {
		received <- msg
	}, nil, ctx)
	writer.Start()

	indexer := NewDetectionIndexer(localSwiftTestDatasetIndex(t), writer)
	indexer.Index(nil, actor.Message[DetectionRow]{Rows: []DetectionRow{
		{DetectionID: "432", DatasetID: "6", LSXPS_ID: "190602", Band: 1},
		{DetectionID: "474", DatasetID: "1", LSXPS_ID: "", Band: 1},
	}})

	writer.Stop()
	select {
	case msg := <-received:
		t.Fatalf("unexpected message sent to writer: %+v", msg)
	default:
	}
}

func TestLocalSwiftDetectionIndexerPropagatesErrors(t *testing.T) {
	ctx := t.Context()
	received := make(chan actor.Message[repository.SwiftDetection], 1)
	writer := actor.New("test-writer", 1, func(_ *actor.Actor[repository.SwiftDetection], msg actor.Message[repository.SwiftDetection]) {
		received <- msg
	}, nil, ctx)
	writer.Start()
	defer writer.Stop()

	indexer := NewDetectionIndexer(localSwiftTestDatasetIndex(t), writer)

	readErr := context.Canceled
	indexer.Index(nil, actor.Message[DetectionRow]{Error: readErr})
	msg := <-received
	require.ErrorIs(t, msg.Error, readErr)

	indexer.Index(nil, actor.Message[DetectionRow]{Rows: []DetectionRow{{
		DetectionID: "471",
		DatasetID:   "1",
		LSXPS_ID:    "190601",
		Band:        4,
	}}})
	msg = <-received
	require.Error(t, msg.Error)
}
