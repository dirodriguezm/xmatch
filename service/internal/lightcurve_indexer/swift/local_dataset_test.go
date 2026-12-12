package swift

import (
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

type localDatasetBatch struct {
	rows []DatasetRow
	err  error
}

type localDatasetStubReader struct {
	batches  []localDatasetBatch
	closed   bool
	closeErr error
}

func (r *localDatasetStubReader) Read() ([]DatasetRow, error) { return nil, io.EOF }

func (r *localDatasetStubReader) ReadBatch() ([]DatasetRow, error) {
	if len(r.batches) == 0 {
		return nil, io.EOF
	}
	batch := r.batches[0]
	r.batches = r.batches[1:]
	return batch.rows, batch.err
}

func (r *localDatasetStubReader) Close() error {
	r.closed = true
	return r.closeErr
}

func TestLocalSwiftLoadDatasetIndexAcrossBatchesAndPartialEOF(t *testing.T) {
	r := &localDatasetStubReader{batches: []localDatasetBatch{
		{rows: []DatasetRow{
			{DatasetID: "1", MidTime_MJD: "53373.46414"},
			{DatasetID: "2", MidTime_MJD: "53373.55108"},
		}},
		{rows: []DatasetRow{
			{DatasetID: "3", MidTime_MJD: "53374.1"},
		}, err: io.EOF},
	}}

	index, err := LoadDatasetIndex(r)
	require.NoError(t, err)
	require.True(t, r.closed)

	mjd, err := index.MJD("1")
	require.NoError(t, err)
	require.Equal(t, 53373.46414, mjd)

	mjd, err = index.MJD("3")
	require.NoError(t, err)
	require.Equal(t, 53374.1, mjd)
}

func TestLocalSwiftLoadDatasetIndexRejectsInvalidMJD(t *testing.T) {
	for _, value := range []string{"", "not-a-number", "NaN"} {
		t.Run(value, func(t *testing.T) {
			r := &localDatasetStubReader{batches: []localDatasetBatch{
				{rows: []DatasetRow{{DatasetID: "1", MidTime_MJD: value}}, err: io.EOF},
			}}

			_, err := LoadDatasetIndex(r)
			require.Error(t, err)
			require.True(t, r.closed)
		})
	}
}

func TestLocalSwiftLoadDatasetIndexRejectsConflictingDuplicateIDs(t *testing.T) {
	r := &localDatasetStubReader{batches: []localDatasetBatch{
		{rows: []DatasetRow{
			{DatasetID: "1", MidTime_MJD: "53373.1"},
			{DatasetID: "1", MidTime_MJD: "53373.2"},
		}, err: io.EOF},
	}}

	_, err := LoadDatasetIndex(r)
	require.Error(t, err)
	require.True(t, r.closed)
}

func TestLocalSwiftLoadDatasetIndexAllowsIdenticalDuplicateIDs(t *testing.T) {
	r := &localDatasetStubReader{batches: []localDatasetBatch{
		{rows: []DatasetRow{
			{DatasetID: "1", MidTime_MJD: "53373.1"},
			{DatasetID: "1", MidTime_MJD: "53373.1"},
		}, err: io.EOF},
	}}

	index, err := LoadDatasetIndex(r)
	require.NoError(t, err)
	mjd, err := index.MJD("1")
	require.NoError(t, err)
	require.Equal(t, 53373.1, mjd)
}

func TestLocalSwiftDatasetIndexMJDUnknownReturnsError(t *testing.T) {
	r := &localDatasetStubReader{batches: []localDatasetBatch{
		{rows: []DatasetRow{{DatasetID: "1", MidTime_MJD: "53373.1"}}, err: io.EOF},
	}}
	index, err := LoadDatasetIndex(r)
	require.NoError(t, err)

	_, err = index.MJD("missing")
	require.ErrorIs(t, err, ErrUnknownDataset)
}

func TestLocalSwiftLoadDatasetIndexPropagatesReadAndCloseErrors(t *testing.T) {
	readErr := errors.New("read failed")
	r := &localDatasetStubReader{batches: []localDatasetBatch{{err: readErr}}}
	_, err := LoadDatasetIndex(r)
	require.ErrorIs(t, err, readErr)
	require.True(t, r.closed)

	closeErr := errors.New("close failed")
	r = &localDatasetStubReader{batches: []localDatasetBatch{{err: io.EOF}}, closeErr: closeErr}
	_, err = LoadDatasetIndex(r)
	require.ErrorIs(t, err, closeErr)
	require.True(t, r.closed)
}
