package swift_test

import (
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/dirodriguezm/xmatch/service/internal/search/lightcurve"
	swiftmodel "github.com/dirodriguezm/xmatch/service/internal/search/lightcurve/swift"
	"github.com/stretchr/testify/require"
)

func TestNewDetectionCopiesEveryField(t *testing.T) {
	model := repository.SwiftDetection{
		DetectionID:           "det-1",
		DatasetID:             "ds-1",
		ObsID:                 "00046002005",
		LsxpsID:               "190601",
		Band:                  3,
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
	}

	got := swiftmodel.NewDetection(model)
	require.Equal(t, swiftmodel.Detection{
		DetectionID:           "det-1",
		DatasetID:             "ds-1",
		ObsID:                 "00046002005",
		LSXPSID:               "190601",
		Band:                  3,
		CorrectedExposure:     25838.5,
		RA:                    7.12212,
		RAPos:                 0.0005026,
		RANeg:                 -0.000517,
		Decl:                  -59.87799,
		DeclPos:               0.0002413,
		DeclNeg:               -0.0002313,
		NearestNeighbour:      81.09,
		DetFlag:               2,
		OpticalLoadingWarning: 0.25,
		StrayLightWarning:     1,
		SNR:                   6.5,
		CtsInPSFFit:           82,
		BGRateInPSFFit:        7.537e-07,
		Rate:                  3.535e-03,
		RatePos:               4.546e-04,
		RateNeg:               -6.223e-04,
		CtsInRate:             91,
		Mjd:                   53373.46414,
	}, got)
}

func TestDetectionImplementsLightcurveObject(t *testing.T) {
	detection := swiftmodel.NewDetection(repository.SwiftDetection{
		DetectionID: "det-1",
		LsxpsID:     "190601",
		Rate:        0.003535,
		RatePos:     0.0004546,
		RateNeg:     -0.0006223,
		Mjd:         53373.46414,
	})

	var object lightcurve.LightcurveObject = detection
	require.Equal(t, "det-1", object.GetId())
	require.Equal(t, "190601", object.GetObjectId())
	require.Equal(t, 0.003535, object.GetBrightness())
	require.Equal(t, float32(0.0006223), object.GetBrightnessError())
	require.Equal(t, 53373.46414, object.GetMjd())
}

func TestDetectionGetBrightnessError(t *testing.T) {
	tests := []struct {
		name     string
		ratePos  float64
		rateNeg  float64
		expected float32
	}{
		{name: "positive dominates", ratePos: 0.3, rateNeg: -0.2, expected: 0.3},
		{name: "negative dominates", ratePos: 0.2, rateNeg: -0.5, expected: 0.5},
		{name: "negative positive error", ratePos: -0.7, rateNeg: -0.4, expected: 0.7},
		{name: "both negative negative error dominates", ratePos: -0.3, rateNeg: -0.8, expected: 0.8},
		{name: "both positive", ratePos: 0.4, rateNeg: 0.6, expected: 0.6},
		{name: "both zero", ratePos: 0, rateNeg: 0, expected: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := swiftmodel.Detection{RatePos: tt.ratePos, RateNeg: tt.rateNeg}
			require.Equal(t, tt.expected, d.GetBrightnessError())
		})
	}
}
