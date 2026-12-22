package swift

import (
	"github.com/dirodriguezm/xmatch/service/internal/repository"
)

// InputSchema maps the LSXPS Sources CSV files (LSXPS_Sources.csv and its
// clean / ultra-clean variants) from https://www.swift.ac.uk/LSXPS/.
//
// The CSV reader fills fields by position, not by header name, so this
// struct lists the source columns in file order up to APECUnabsFlux_neg
// (column 126). Columns the swift table does not store are blank (_)
// fields: the reader skips them. Columns after 126 are ignored.
// Nullable columns are pointers, so an empty CSV value becomes NULL.
type InputSchema struct {
	LSXPSID               int64    `parquet:"name=LSXPS_ID, type=INT64"`     // 1
	IAUName               string   `parquet:"name=IAUName, type=BYTE_ARRAY"` // 2
	RA                    float64  `parquet:"name=RA, type=DOUBLE"`          // 3
	Dec                   float64  `parquet:"name=Decl, type=DOUBLE"`        // 4
	Err90                 *float64 `parquet:"name=Err90, type=DOUBLE"`       // 5
	_                     string   // 6 AstromType (unused)
	_                     string   // 7 l (unused)
	_                     string   // 8 b (unused)
	_                     string   // 9 MeanOffAxisAngle (unused)
	NearestNeighbour      *float64 `parquet:"name=NearestNeighbour, type=DOUBLE"` // 10
	_                     string   // 11 NearestOKNeighbour (unused)
	NearestNeighbourID    *int64   `parquet:"name=NearestNeighbour_ID, type=INT64"` // 12
	_                     string   // 13 NearestOKNeighbour_ID (unused)
	_                     string   // 14 HPPIX (unused)
	_                     string   // 15 Exposure (unused)
	_                     string   // 16 FirstObsDate (unused)
	_                     string   // 17 LastObsDate (unused)
	_                     string   // 18 FirstObsMET (unused)
	_                     string   // 19 LastObsMET (unused)
	_                     string   // 20 FirstDetDate (unused)
	_                     string   // 21 LastDetDate (unused)
	_                     string   // 22 FirstDetMET (unused)
	_                     string   // 23 LastDetMET (unused)
	_                     string   // 24 FirstBlindDetDate (unused)
	_                     string   // 25 LastBlindDetDate (unused)
	_                     string   // 26 FirstBlindDetMET (unused)
	_                     string   // 27 LastBlindDetMET (unused)
	_                     string   // 28 NumObs (unused)
	_                     string   // 29 NumBlindDetObs (unused)
	_                     string   // 30 NumDetObs (unused)
	_                     string   // 31 BestDetectionID (unused)
	_                     string   // 32 NonBlindDet_band0 (unused)
	_                     string   // 33 NonBlindDet_band1 (unused)
	_                     string   // 34 NonBlindDet_band2 (unused)
	_                     string   // 35 NonBlindDet_band3 (unused)
	_                     string   // 36 DetFlag (unused)
	_                     string   // 37 Fieldflag (unused)
	_                     string   // 38 DetFlag_band0 (unused)
	_                     string   // 39 DetFlag_band1 (unused)
	_                     string   // 40 DetFlag_band2 (unused)
	_                     string   // 41 DetFlag_band3 (unused)
	_                     string   // 42 OpticalLoadingWarning (unused)
	_                     string   // 43 StrayLightWarning (unused)
	_                     string   // 44 NearBrightSourceWarning (unused)
	_                     string   // 45 IsPotentialAlias (unused)
	_                     string   // 46 WhenAdded (unused)
	_                     string   // 47 StillDetected (unused)
	_                     string   // 48 ProcessedStatus (unused)
	_                     string   // 49 WhenModified (unused)
	RateBand0             *float64 `parquet:"name=Rate_band0, type=DOUBLE"`     // 50
	RateBand0Pos          *float64 `parquet:"name=Rate_band0_pos, type=DOUBLE"` // 51
	RateBand0Neg          *float64 `parquet:"name=Rate_band0_neg, type=DOUBLE"` // 52
	_                     string   // 53 HR1 (unused)
	_                     string   // 54 HR1_pos (unused)
	_                     string   // 55 HR1_neg (unused)
	_                     string   // 56 HR2 (unused)
	_                     string   // 57 HR2_pos (unused)
	_                     string   // 58 HR2_neg (unused)
	RateBand1             *float64 `parquet:"name=Rate_band1, type=DOUBLE"`     // 59
	RateBand1Pos          *float64 `parquet:"name=Rate_band1_pos, type=DOUBLE"` // 60
	RateBand1Neg          *float64 `parquet:"name=Rate_band1_neg, type=DOUBLE"` // 61
	RateBand2             *float64 `parquet:"name=Rate_band2, type=DOUBLE"`     // 62
	RateBand2Pos          *float64 `parquet:"name=Rate_band2_pos, type=DOUBLE"` // 63
	RateBand2Neg          *float64 `parquet:"name=Rate_band2_neg, type=DOUBLE"` // 64
	RateBand3             *float64 `parquet:"name=Rate_band3, type=DOUBLE"`     // 65
	RateBand3Pos          *float64 `parquet:"name=Rate_band3_pos, type=DOUBLE"` // 66
	RateBand3Neg          *float64 `parquet:"name=Rate_band3_neg, type=DOUBLE"` // 67
	CountsBand0           *float64 `parquet:"name=Counts_band0, type=DOUBLE"`   // 68
	CountsBand1           *float64 `parquet:"name=Counts_band1, type=DOUBLE"`   // 69
	CountsBand2           *float64 `parquet:"name=Counts_band2, type=DOUBLE"`   // 70
	CountsBand3           *float64 `parquet:"name=Counts_band3, type=DOUBLE"`   // 71
	_                     string   // 72 BgCounts_band0 (unused)
	_                     string   // 73 BgCounts_band1 (unused)
	_                     string   // 74 BgCounts_band2 (unused)
	_                     string   // 75 BgCounts_band3 (unused)
	_                     string   // 76 RateCF_band0 (unused)
	_                     string   // 77 RateCF_band1 (unused)
	_                     string   // 78 RateCF_band2 (unused)
	_                     string   // 79 RateCF_band3 (unused)
	_                     string   // 80 UL_band0 (unused)
	_                     string   // 81 UL_band1 (unused)
	_                     string   // 82 UL_band2 (unused)
	_                     string   // 83 UL_band3 (unused)
	_                     string   // 84 PeakRate_band0 (unused)
	_                     string   // 85 PeakRate_band0_pos (unused)
	_                     string   // 86 PeakRate_band0_neg (unused)
	_                     string   // 87 PeakRate_band1 (unused)
	_                     string   // 88 PeakRate_band1_pos (unused)
	_                     string   // 89 PeakRate_band1_neg (unused)
	_                     string   // 90 PeakRate_band2 (unused)
	_                     string   // 91 PeakRate_band2_pos (unused)
	_                     string   // 92 PeakRate_band2_neg (unused)
	_                     string   // 93 PeakRate_band3 (unused)
	_                     string   // 94 PeakRate_band3_pos (unused)
	_                     string   // 95 PeakRate_band3_neg (unused)
	PvarPchiSnapshotBand0 *float64 `parquet:"name=PvarPchiSnapshot_band0, type=DOUBLE"` // 96
	_                     string   // 97 PvarPchiSnapshot_band1 (unused)
	_                     string   // 98 PvarPchiSnapshot_band2 (unused)
	_                     string   // 99 PvarPchiSnapshot_band3 (unused)
	_                     string   // 100 PvarPchiSnapshot_HR1 (unused)
	_                     string   // 101 PvarPchiSnapshot_HR2 (unused)
	_                     string   // 102 PvarPchiObsID_band0 (unused)
	_                     string   // 103 PvarPchiObsID_band1 (unused)
	_                     string   // 104 PvarPchiObsID_band2 (unused)
	_                     string   // 105 PvarPchiObsID_band3 (unused)
	_                     string   // 106 PvarPchiObsID_HR1 (unused)
	_                     string   // 107 PvarPchiObsID_HR2 (unused)
	GalacticNH            *float64 `parquet:"name=GalacticNH, type=DOUBLE"`        // 108
	WhichPow              *string  `parquet:"name=WhichPow, type=BYTE_ARRAY"`      // 109
	WhichAPEC             *string  `parquet:"name=WhichAPEC, type=BYTE_ARRAY"`     // 110
	PowECFO               *float64 `parquet:"name=PowECFO, type=DOUBLE"`           // 111
	PowECFU               *float64 `parquet:"name=PowECFU, type=DOUBLE"`           // 112
	PowFlux               *float64 `parquet:"name=PowFlux, type=DOUBLE"`           // 113
	PowFluxPos            *float64 `parquet:"name=PowFlux_pos, type=DOUBLE"`       // 114
	PowFluxNeg            *float64 `parquet:"name=PowFlux_neg, type=DOUBLE"`       // 115
	PowUnabsFlux          *float64 `parquet:"name=PowUnabsFlux, type=DOUBLE"`      // 116
	PowUnabsFluxPos       *float64 `parquet:"name=PowUnabsFlux_pos, type=DOUBLE"`  // 117
	PowUnabsFluxNeg       *float64 `parquet:"name=PowUnabsFlux_neg, type=DOUBLE"`  // 118
	APECECFO              *float64 `parquet:"name=APECECFO, type=DOUBLE"`          // 119
	APECECFU              *float64 `parquet:"name=APECECFU, type=DOUBLE"`          // 120
	APECFlux              *float64 `parquet:"name=APECFlux, type=DOUBLE"`          // 121
	APECFluxPos           *float64 `parquet:"name=APECFlux_pos, type=DOUBLE"`      // 122
	APECFluxNeg           *float64 `parquet:"name=APECFlux_neg, type=DOUBLE"`      // 123
	APECUnabsFlux         *float64 `parquet:"name=APECUnabsFlux, type=DOUBLE"`     // 124
	APECUnabsFluxPos      *float64 `parquet:"name=APECUnabsFlux_pos, type=DOUBLE"` // 125
	APECUnabsFluxNeg      *float64 `parquet:"name=APECUnabsFlux_neg, type=DOUBLE"` // 126
}

func (r InputSchema) GetCoordinates() (float64, float64) {
	return r.RA, r.Dec
}

// MastercatID uses IAUName (e.g. "LSXPS J123456.7+123456"), which is unique
// and does not collide with other catalogs' ids in mastercat.
func (r InputSchema) MastercatID() string {
	return r.IAUName
}

func (r InputSchema) ConvertToMetadata() (repository.Swift, error) {
	return repository.Swift{
		ID:                    r.IAUName,
		LsxpsID:               r.LSXPSID,
		Ra:                    new(r.RA),
		Decl:                  new(r.Dec),
		Err90:                 r.Err90,
		NearestNeighbour:      r.NearestNeighbour,
		NearestNeighbourID:    r.NearestNeighbourID,
		RateBand0:             r.RateBand0,
		RateBand0Pos:          r.RateBand0Pos,
		RateBand0Neg:          r.RateBand0Neg,
		RateBand1:             r.RateBand1,
		RateBand1Pos:          r.RateBand1Pos,
		RateBand1Neg:          r.RateBand1Neg,
		RateBand2:             r.RateBand2,
		RateBand2Pos:          r.RateBand2Pos,
		RateBand2Neg:          r.RateBand2Neg,
		RateBand3:             r.RateBand3,
		RateBand3Pos:          r.RateBand3Pos,
		RateBand3Neg:          r.RateBand3Neg,
		CountsBand0:           r.CountsBand0,
		CountsBand1:           r.CountsBand1,
		CountsBand2:           r.CountsBand2,
		CountsBand3:           r.CountsBand3,
		PvarPchiSnapshotBand0: r.PvarPchiSnapshotBand0,
		GalacticNh:            r.GalacticNH,
		WhichPow:              r.WhichPow,
		WhichApec:             r.WhichAPEC,
		PowEcfo:               r.PowECFO,
		PowEcfu:               r.PowECFU,
		PowFlux:               r.PowFlux,
		PowFluxPos:            r.PowFluxPos,
		PowFluxNeg:            r.PowFluxNeg,
		PowUnabsFlux:          r.PowUnabsFlux,
		PowUnabsFluxPos:       r.PowUnabsFluxPos,
		PowUnabsFluxNeg:       r.PowUnabsFluxNeg,
		ApecEcfo:              r.APECECFO,
		ApecEcfu:              r.APECECFU,
		ApecFlux:              r.APECFlux,
		ApecFluxPos:           r.APECFluxPos,
		ApecFluxNeg:           r.APECFluxNeg,
		ApecUnabsFlux:         r.APECUnabsFlux,
		ApecUnabsFluxPos:      r.APECUnabsFluxPos,
		ApecUnabsFluxNeg:      r.APECUnabsFluxNeg,
	}, nil
}
