package swift

import (
	"context"
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/dirodriguezm/xmatch/service/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoundTrip(t *testing.T) {
	queries := testutils.CatalogDB(t)
	ctx := context.Background()

	raw := InputSchema{
		LSXPSID:   12345,
		IAUName:   "LSXPS J000000.0+000000",
		RA:        12.3,
		Dec:       -4.5,
		RateBand0: new(0.5),
		PowFlux:   new(3.4e-13),
	}

	ra, dec := raw.GetCoordinates()
	mastercat := repository.Mastercat{
		ID:   raw.MastercatID(),
		Ipix: 42,
		Ra:   ra,
		Dec:  dec,
		Cat:  "swift",
	}
	require.NoError(t, repository.BulkInsert(ctx, queries, []repository.Mastercat{mastercat}))

	metadata, err := raw.ConvertToMetadata()
	require.NoError(t, err)
	require.NoError(t, repository.BulkInsert(ctx, queries, []repository.Swift{metadata}))

	byID, err := queries.GetSwift(ctx, "LSXPS J000000.0+000000")
	require.NoError(t, err)
	assert.Equal(t, int64(12345), byID.LsxpsID)
	require.NotNil(t, byID.RateBand0)
	assert.Equal(t, 0.5, *byID.RateBand0)
	require.NotNil(t, byID.PowFlux)
	assert.Equal(t, 3.4e-13, *byID.PowFlux)
	assert.Nil(t, byID.ApecFlux)

	bulk, err := queries.BulkGetSwift(ctx, []string{"LSXPS J000000.0+000000"})
	require.NoError(t, err)
	require.Len(t, bulk, 1)
	assert.Equal(t, "LSXPS J000000.0+000000", bulk[0].ID)
}
