// Package swift models Swift detections stored in the XWave database.
package swift

import (
	"math"

	"github.com/dirodriguezm/xmatch/service/internal/repository"
)

type Detection struct {
	DetectionID           string  `json:"detection_id"`
	DatasetID             string  `json:"dataset_id"`
	ObsID                 string  `json:"obs_id"`
	LSXPSID               string  `json:"lsxps_id"`
	Band                  int64   `json:"band"`
	CorrectedExposure     float64 `json:"corrected_exposure"`
	RA                    float64 `json:"ra"`
	RAPos                 float64 `json:"ra_pos"`
	RANeg                 float64 `json:"ra_neg"`
	Decl                  float64 `json:"decl"`
	DeclPos               float64 `json:"decl_pos"`
	DeclNeg               float64 `json:"decl_neg"`
	NearestNeighbour      float64 `json:"nearest_neighbour"`
	DetFlag               int64   `json:"det_flag"`
	OpticalLoadingWarning float64 `json:"optical_loading_warning"`
	StrayLightWarning     int64   `json:"stray_light_warning"`
	SNR                   float64 `json:"snr"`
	CtsInPSFFit           int64   `json:"cts_in_psf_fit"`
	BGRateInPSFFit        float64 `json:"bg_rate_in_psf_fit"`
	Rate                  float64 `json:"rate"`
	RatePos               float64 `json:"rate_pos"`
	RateNeg               float64 `json:"rate_neg"`
	CtsInRate             int64   `json:"cts_in_rate"`
	Mjd                   float64 `json:"mjd"`
}

func NewDetection(model repository.SwiftDetection) Detection {
	return Detection{
		DetectionID:           model.DetectionID,
		DatasetID:             model.DatasetID,
		ObsID:                 model.ObsID,
		LSXPSID:               model.LsxpsID,
		Band:                  model.Band,
		CorrectedExposure:     model.CorrectedExposure,
		RA:                    model.Ra,
		RAPos:                 model.RaPos,
		RANeg:                 model.RaNeg,
		Decl:                  model.Decl,
		DeclPos:               model.DeclPos,
		DeclNeg:               model.DeclNeg,
		NearestNeighbour:      model.NearestNeighbour,
		DetFlag:               model.DetFlag,
		OpticalLoadingWarning: model.OpticalLoadingWarning,
		StrayLightWarning:     model.StrayLightWarning,
		SNR:                   model.Snr,
		CtsInPSFFit:           model.CtsInPsfFit,
		BGRateInPSFFit:        model.BgRateInPsfFit,
		Rate:                  model.Rate,
		RatePos:               model.RatePos,
		RateNeg:               model.RateNeg,
		CtsInRate:             model.CtsInRate,
		Mjd:                   model.Mjd,
	}
}

func (d Detection) GetId() string {
	return d.DetectionID
}

func (d Detection) GetObjectId() string {
	return d.LSXPSID
}

func (d Detection) GetBrightness() float64 {
	return d.Rate
}

func (d Detection) GetBrightnessError() float32 {
	return float32(math.Max(math.Abs(d.RatePos), math.Abs(d.RateNeg)))
}

func (d Detection) GetMjd() float64 {
	return d.Mjd
}
