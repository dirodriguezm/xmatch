package repository_test

import (
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/dirodriguezm/xmatch/service/internal/testutils"
	"github.com/stretchr/testify/require"
)

func TestFindSwiftDetectionsByObjectIDs(t *testing.T) {
	queries := testutils.CatalogDB(t)
	ctx := t.Context()
	for _, detection := range []repository.SwiftDetection{
		{DetectionID: "det-1", LsxpsID: "object-1", Rate: 0.01},
		{DetectionID: "det-2", LsxpsID: "object-1", Rate: 0.02},
		{DetectionID: "det-3", LsxpsID: "object-2", Rate: 0.03},
	} {
		require.NoError(t, queries.InsertSwiftDetection(ctx, repository.InsertSwiftDetectionParams(detection)))
	}

	rows, err := queries.FindSwiftDetectionsByObjectIDs(ctx, []string{"object-1", "object-2", "missing-object"})
	require.NoError(t, err)
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.DetectionID)
	}
	require.ElementsMatch(t, []string{"det-1", "det-2", "det-3"}, ids)

	rows, err = queries.FindSwiftDetectionsByObjectIDs(ctx, []string{"missing-object"})
	require.NoError(t, err)
	require.Empty(t, rows)

	rows, err = queries.FindSwiftDetectionsByObjectIDs(ctx, []string{})
	require.NoError(t, err)
	require.Empty(t, rows)
}
