package csvreader

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type nullableRow struct {
	ID    string
	Flux  *float64
	Count *int64
	Kind  *string
	_     string // skipped column
	Ok    *bool
}

func TestFillStructFromStrings_PointerFields(t *testing.T) {
	var row nullableRow
	err := fillStructFromStrings(&row, []string{"a", "1.5", "7", "fitted", "ignored", "true"})
	require.NoError(t, err)
	assert.Equal(t, "a", row.ID)
	require.NotNil(t, row.Flux)
	assert.Equal(t, 1.5, *row.Flux)
	require.NotNil(t, row.Count)
	assert.Equal(t, int64(7), *row.Count)
	require.NotNil(t, row.Kind)
	assert.Equal(t, "fitted", *row.Kind)
	require.NotNil(t, row.Ok)
	assert.True(t, *row.Ok)
}

func TestFillStructFromStrings_PointerFieldsNull(t *testing.T) {
	var row nullableRow
	err := fillStructFromStrings(&row, []string{"a", "", "NULL", "", "x", "nan"})
	require.NoError(t, err)
	assert.Nil(t, row.Flux)
	assert.Nil(t, row.Count)
	assert.Nil(t, row.Kind)
	assert.Nil(t, row.Ok)
}

func TestFillStructFromStrings_PointerFieldInvalid(t *testing.T) {
	var row nullableRow
	err := fillStructFromStrings(&row, []string{"a", "not-a-number", "", "", "", ""})
	require.Error(t, err)
}
