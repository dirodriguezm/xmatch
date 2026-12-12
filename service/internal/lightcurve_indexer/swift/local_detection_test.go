package swift

import (
	"testing"

	csvreader "github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/reader/csv"
	"github.com/dirodriguezm/xmatch/service/internal/catalog_indexer/source"
	"github.com/dirodriguezm/xmatch/service/internal/config"
	"github.com/stretchr/testify/require"
)

const localSwiftLSXPSDetectionsHeader = "DetectionID,DatasetID,ObsID,ObsSourceID,LSXPS_ID,SourceNo,Band,CorrectedExposure,ExposureFraction,OffaxisAngle,RA,RA_pos,RA_neg,Decl,Decl_pos,Decl_neg,Err90,RA_corrected,Decl_corrected,Err90_corrected,l,b,l_corrected,b_corrected,IMG_X,IMG_Y,NearestNeighbour,NearestOKNeighbour,DetFlag,OpticalLoadingWarning,StrayLightWarning,NearBrightSourceWarning,MatchesKnownExtended,PileupFitted,SNR,CtsInPSFFit,BGRateInPSFFit,Cstat,Cstat_nosrc,L_src,Cstat_flat,Lflat,FracPix,Pileup_S,Pileup_l,Pileup_c,Pileup_tau,Cstat_altPileup,PSF_Fit_Radius,CellDetect_BoxWidth,Rate,Rate_pos,Rate_neg,CtsInRate,BGCtsInRate,Rate_CF,BGRateInRate"

const localSwiftLSXPSDetectionRow1 = "471,1,00046002005,240,190601,1,0,25838.5,0.98,3.35,7.12212,0.0005026,-0.0005170,-59.87799,0.0002413,-0.0002413,4.0,7.12296,-59.87694,12.2,308.21912,-57.01405,308.21867,-57.01516,548.492,583.331,81.09,81.09,0,0.000000,0,0,0,0,6.5,82,7.537e-07,219.8,557.4,40.0,338.4,40.0,1.00,0.11,11.95,10.00,1.05,213.7,12,14,3.535e-03,4.546e-04,-4.223e-04,82,8.880e+00,1.28,7.537e-07"

const localSwiftLSXPSDetectionRow2 = "472,1,00046002005,242,190604,2,0,24489.4,0.92,5.99,7.04525,0.0004984,-0.0004913,-59.99761,0.0002528,-0.0002471,4.0,7.04610,-59.99657,12.2,308.25275,-56.88973,308.25229,-56.89083,607.017,400.557,112.32,112.32,0,0.000000,0,0,0,0,6.3,70,9.169e-07,178.6,477.3,40.0,327.7,40.0,1.00,0.78,50.00,5.01,199.66,178.6,12,14,3.052e-03,4.447e-04,-4.106e-04,70,1.019e+01,1.35,9.169e-07"

func TestLocalSwiftDetectionRowPositionalMapping(t *testing.T) {
	csv := localSwiftLSXPSDetectionsHeader + "\n" + localSwiftLSXPSDetectionRow1 + "\n" + localSwiftLSXPSDetectionRow2 + "\n"
	src, err := source.NewSource(config.SourceConfig{
		Url:         "buffer:" + csv,
		Type:        "csv",
		CatalogName: "swift",
	})
	require.NoError(t, err)

	r, err := csvreader.NewCsvReader[DetectionRow](src, csvreader.WithCsvBatchSize[DetectionRow](1))
	require.NoError(t, err)

	rows, err := r.Read()
	require.NoError(t, err)
	require.Len(t, rows, 2)

	first := rows[0]
	require.Equal(t, "471", first.DetectionID)
	require.Equal(t, "1", first.DatasetID)
	require.Equal(t, "00046002005", first.ObsID)
	require.Equal(t, "240", first.ObsSourceID)
	require.Equal(t, "190601", first.LSXPS_ID)
	require.Equal(t, int64(1), first.SourceNo)
	require.Equal(t, int64(0), first.Band)
	require.InDelta(t, 308.21912, first.L, 1e-12)
	require.InDelta(t, -57.01405, first.B, 1e-12)
	require.Equal(t, int64(14), first.CellDetect_BoxWidth)
	require.InDelta(t, 3.535e-03, first.Rate, 1e-12)
	require.InDelta(t, 4.546e-04, first.Rate_pos, 1e-12)
	require.InDelta(t, -4.223e-04, first.Rate_neg, 1e-12)
	require.Equal(t, int64(82), first.CtsInRate)

	second := rows[1]
	require.Equal(t, "472", second.DetectionID)
	require.Equal(t, "190604", second.LSXPS_ID)
	require.InDelta(t, 3.052e-03, second.Rate, 1e-12)
	require.InDelta(t, -4.106e-04, second.Rate_neg, 1e-12)
	require.Equal(t, int64(70), second.CtsInRate)
}
