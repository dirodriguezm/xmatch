package swift

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lsxpsSourcesColumns is the documented column order of the LSXPS Sources
// table (https://www.swift.ac.uk/LSXPS/docs.php) up to APECUnabsFlux_neg.
var lsxpsSourcesColumns = []string{
	"LSXPS_ID",
	"IAUName",
	"RA",
	"Decl",
	"Err90",
	"AstromType",
	"l",
	"b",
	"MeanOffAxisAngle",
	"NearestNeighbour",
	"NearestOKNeighbour",
	"NearestNeighbour_ID",
	"NearestOKNeighbour_ID",
	"HPPIX",
	"Exposure",
	"FirstObsDate",
	"LastObsDate",
	"FirstObsMET",
	"LastObsMET",
	"FirstDetDate",
	"LastDetDate",
	"FirstDetMET",
	"LastDetMET",
	"FirstBlindDetDate",
	"LastBlindDetDate",
	"FirstBlindDetMET",
	"LastBlindDetMET",
	"NumObs",
	"NumBlindDetObs",
	"NumDetObs",
	"BestDetectionID",
	"NonBlindDet_band0",
	"NonBlindDet_band1",
	"NonBlindDet_band2",
	"NonBlindDet_band3",
	"DetFlag",
	"Fieldflag",
	"DetFlag_band0",
	"DetFlag_band1",
	"DetFlag_band2",
	"DetFlag_band3",
	"OpticalLoadingWarning",
	"StrayLightWarning",
	"NearBrightSourceWarning",
	"IsPotentialAlias",
	"WhenAdded",
	"StillDetected",
	"ProcessedStatus",
	"WhenModified",
	"Rate_band0",
	"Rate_band0_pos",
	"Rate_band0_neg",
	"HR1",
	"HR1_pos",
	"HR1_neg",
	"HR2",
	"HR2_pos",
	"HR2_neg",
	"Rate_band1",
	"Rate_band1_pos",
	"Rate_band1_neg",
	"Rate_band2",
	"Rate_band2_pos",
	"Rate_band2_neg",
	"Rate_band3",
	"Rate_band3_pos",
	"Rate_band3_neg",
	"Counts_band0",
	"Counts_band1",
	"Counts_band2",
	"Counts_band3",
	"BgCounts_band0",
	"BgCounts_band1",
	"BgCounts_band2",
	"BgCounts_band3",
	"RateCF_band0",
	"RateCF_band1",
	"RateCF_band2",
	"RateCF_band3",
	"UL_band0",
	"UL_band1",
	"UL_band2",
	"UL_band3",
	"PeakRate_band0",
	"PeakRate_band0_pos",
	"PeakRate_band0_neg",
	"PeakRate_band1",
	"PeakRate_band1_pos",
	"PeakRate_band1_neg",
	"PeakRate_band2",
	"PeakRate_band2_pos",
	"PeakRate_band2_neg",
	"PeakRate_band3",
	"PeakRate_band3_pos",
	"PeakRate_band3_neg",
	"PvarPchiSnapshot_band0",
	"PvarPchiSnapshot_band1",
	"PvarPchiSnapshot_band2",
	"PvarPchiSnapshot_band3",
	"PvarPchiSnapshot_HR1",
	"PvarPchiSnapshot_HR2",
	"PvarPchiObsID_band0",
	"PvarPchiObsID_band1",
	"PvarPchiObsID_band2",
	"PvarPchiObsID_band3",
	"PvarPchiObsID_HR1",
	"PvarPchiObsID_HR2",
	"GalacticNH",
	"WhichPow",
	"WhichAPEC",
	"PowECFO",
	"PowECFU",
	"PowFlux",
	"PowFlux_pos",
	"PowFlux_neg",
	"PowUnabsFlux",
	"PowUnabsFlux_pos",
	"PowUnabsFlux_neg",
	"APECECFO",
	"APECECFU",
	"APECFlux",
	"APECFlux_pos",
	"APECFlux_neg",
	"APECUnabsFlux",
	"APECUnabsFlux_pos",
	"APECUnabsFlux_neg",
}

// The CSV reader maps by position, so every named field of InputSchema must
// sit at the index of the LSXPS column its parquet tag names.
func TestInputSchemaMatchesLSXPSColumnOrder(t *testing.T) {
	typ := reflect.TypeFor[InputSchema]()
	require.Equal(t, len(lsxpsSourcesColumns), typ.NumField())
	for i := range typ.NumField() {
		tag := typ.Field(i).Tag.Get("parquet")
		if tag == "" {
			continue
		}
		name := strings.TrimPrefix(strings.Split(tag, ",")[0], "name=")
		assert.Equal(t, lsxpsSourcesColumns[i], name, "field %s at position %d", typ.Field(i).Name, i+1)
	}
}

func TestGetCoordinates(t *testing.T) {
	raw := InputSchema{RA: 45.0, Dec: -30.0}
	ra, dec := raw.GetCoordinates()
	assert.Equal(t, 45.0, ra)
	assert.Equal(t, -30.0, dec)
}

func TestMastercatIDUsesIAUName(t *testing.T) {
	raw := InputSchema{LSXPSID: 12345, IAUName: "LSXPS J000000.0+000000"}
	assert.Equal(t, "LSXPS J000000.0+000000", raw.MastercatID())
}

func TestConvertToMetadata(t *testing.T) {
	raw := InputSchema{
		LSXPSID:   12345,
		IAUName:   "LSXPS J000000.0+000000",
		RA:        1.0,
		Dec:       2.0,
		RateBand0: new(0.5),
		PowFlux:   new(3.4e-13),
		WhichPow:  new("Interpolated"),
	}
	result, err := raw.ConvertToMetadata()
	require.NoError(t, err)
	assert.Equal(t, "LSXPS J000000.0+000000", result.ID)
	assert.Equal(t, int64(12345), result.LsxpsID)
	assert.Equal(t, 1.0, *result.Ra)
	assert.Equal(t, 2.0, *result.Decl)
	assert.Equal(t, 0.5, *result.RateBand0)
	assert.Equal(t, 3.4e-13, *result.PowFlux)
	assert.Equal(t, "Interpolated", *result.WhichPow)
	assert.Nil(t, result.ApecFlux)
}
