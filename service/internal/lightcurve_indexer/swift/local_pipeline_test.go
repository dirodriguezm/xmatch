package swift

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/config"
	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/dirodriguezm/xmatch/service/internal/testutils"
	"github.com/stretchr/testify/require"
)

const localSwiftLSXPSDatasetsHeader = "DatasetID,ObsID,DataVersion,IsStackedImage,FieldFlag,RA,Decl,l,b,ImageSize,ExposureUsed,StartTime_UTC,StopTime_UTC,OriginalExposure,StartTime_MET,StopTime_MET,MidTime_MET,MidTime_TDB,MidTime_MJD"

func localSwiftBuildCSV(headers []string, rows [][]string) string {
	lines := []string{strings.Join(headers, ",")}
	for _, row := range rows {
		lines = append(lines, strings.Join(row, ","))
	}
	return strings.Join(lines, "\n") + "\n"
}

func localSwiftRecord(headers []string, values map[string]string) []string {
	row := make([]string, len(headers))
	for i, header := range headers {
		if value, ok := values[header]; ok {
			row[i] = value
		}
	}
	return row
}

func TestLocalSwiftRunIntegration(t *testing.T) {
	db, repo := testutils.CatalogDBWithConn(t)

	datasetHeaders := strings.Split(localSwiftLSXPSDatasetsHeader, ",")
	detectionHeaders := strings.Split(localSwiftLSXPSDetectionsHeader, ",")
	datasets := localSwiftBuildCSV(datasetHeaders, [][]string{
		localSwiftRecord(datasetHeaders, map[string]string{"DatasetID": "1", "MidTime_MJD": "53373.46414"}),
		localSwiftRecord(datasetHeaders, map[string]string{"DatasetID": "2", "MidTime_MJD": "53374.5"}),
	})
	detections := localSwiftBuildCSV(detectionHeaders, [][]string{
		localSwiftRecord(detectionHeaders, map[string]string{
			"DetectionID": "471", "DatasetID": "1", "ObsID": "00046002005", "LSXPS_ID": "190601", "Band": "0",
			"CorrectedExposure": "25838.5", "RA": "7.12212", "RA_pos": "0.0005026", "RA_neg": "-0.000517",
			"Decl": "-59.87799", "Decl_pos": "0.0002413", "Decl_neg": "-0.0002313",
			"NearestNeighbour": "81.09", "DetFlag": "2", "OpticalLoadingWarning": "0.25", "StrayLightWarning": "1",
			"SNR": "6.5", "CtsInPSFFit": "82", "BGRateInPSFFit": "7.537e-07",
			"Rate": "3.535e-03", "Rate_pos": "4.546e-04", "Rate_neg": "-6.223e-04", "CtsInRate": "91",
		}),
		localSwiftRecord(detectionHeaders, map[string]string{
			"DetectionID": "472", "DatasetID": "2", "ObsID": "00046002006", "LSXPS_ID": "190604", "Band": "3",
			"CorrectedExposure": "24489.4", "RA": "7.04525", "RA_pos": "0.0004984", "RA_neg": "-0.0004913",
			"Decl": "-59.99761", "Decl_pos": "0.0002528", "Decl_neg": "-0.0002471",
			"NearestNeighbour": "112.32", "DetFlag": "0", "OpticalLoadingWarning": "0.5", "StrayLightWarning": "0",
			"SNR": "6.3", "CtsInPSFFit": "70", "BGRateInPSFFit": "9.169e-07",
			"Rate": "3.052e-03", "Rate_pos": "", "Rate_neg": "-4.106e-04", "CtsInRate": "75",
		}),
		localSwiftRecord(detectionHeaders, map[string]string{
			"DetectionID": "473", "DatasetID": "1", "LSXPS_ID": "190602", "Band": "1",
			"Rate": "1.0", "Rate_pos": "0.1", "Rate_neg": "0.2", "CtsInRate": "10",
		}),
		localSwiftRecord(detectionHeaders, map[string]string{
			"DetectionID": "432", "DatasetID": "6", "LSXPS_ID": "190603", "Band": "2",
			"Rate": "1.0", "Rate_pos": "0.1", "Rate_neg": "0.2", "CtsInRate": "10",
		}),
		localSwiftRecord(detectionHeaders, map[string]string{
			"DetectionID": "474", "DatasetID": "1", "LSXPS_ID": "", "Band": "2",
			"Rate": "1.0", "Rate_pos": "0.1", "Rate_neg": "0.2", "CtsInRate": "10",
		}),
	})

	cfg := config.LightcurveIndexerConfig{
		Source: config.LightcurveSourceConfig{
			URL:         "buffer:" + detections,
			Type:        "csv",
			CatalogName: "swift",
		},
		Swift: config.SwiftLightcurveConfig{
			DatasetsURL: "buffer:" + datasets,
		},
		Reader: config.ReaderConfig{
			Type:      "csv",
			BatchSize: 2,
		},
		ChannelSize: 10,
	}

	err := Run(t.Context(), cfg, repo)
	require.NoError(t, err)

	var genericTable string
	err = db.QueryRowContext(t.Context(),
		"SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'detections'",
	).Scan(&genericTable)
	require.ErrorIs(t, err, sql.ErrNoRows)

	var hasIndex bool
	require.NoError(t, db.QueryRowContext(t.Context(),
		"SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = 'swift_detections_lsxps_id_idx')",
	).Scan(&hasIndex))
	require.True(t, hasIndex)

	rows, err := repo.GetAllSwiftDetections(t.Context())
	require.NoError(t, err)
	require.Len(t, rows, 3)

	byID := make(map[string]repository.SwiftDetection, len(rows))
	for _, row := range rows {
		byID[row.DetectionID] = row
	}

	expected := map[string]repository.SwiftDetection{
		"471": {
			DetectionID: "471", DatasetID: "1", ObsID: "00046002005", LsxpsID: "190601", Band: 0,
			CorrectedExposure: 25838.5, Ra: 7.12212, RaPos: 0.0005026, RaNeg: -0.000517,
			Decl: -59.87799, DeclPos: 0.0002413, DeclNeg: -0.0002313,
			NearestNeighbour: 81.09, DetFlag: 2, OpticalLoadingWarning: 0.25, StrayLightWarning: 1,
			Snr: 6.5, CtsInPsfFit: 82, BgRateInPsfFit: 7.537e-07,
			Rate: 3.535e-03, RatePos: 4.546e-04, RateNeg: -6.223e-04, CtsInRate: 91,
			Mjd: 53373.46414,
		},
		"472": {
			DetectionID: "472", DatasetID: "2", ObsID: "00046002006", LsxpsID: "190604", Band: 3,
			CorrectedExposure: 24489.4, Ra: 7.04525, RaPos: 0.0004984, RaNeg: -0.0004913,
			Decl: -59.99761, DeclPos: 0.0002528, DeclNeg: -0.0002471,
			NearestNeighbour: 112.32, DetFlag: 0, OpticalLoadingWarning: 0.5, StrayLightWarning: 0,
			Snr: 6.3, CtsInPsfFit: 70, BgRateInPsfFit: 9.169e-07,
			Rate: 3.052e-03, RatePos: 0, RateNeg: -4.106e-04, CtsInRate: 75,
			Mjd: 53374.5,
		},
		"473": {
			DetectionID: "473", DatasetID: "1", LsxpsID: "190602", Band: 1,
			Rate: 1.0, RatePos: 0.1, RateNeg: 0.2, CtsInRate: 10,
			Mjd: 53373.46414,
		},
	}
	require.Equal(t, expected, byID)
}
