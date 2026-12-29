package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/dirodriguezm/xmatch/service/internal/search/conesearch"
	"github.com/dirodriguezm/xmatch/service/internal/search/lightcurve"
	"github.com/dirodriguezm/xmatch/service/internal/testutils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type swiftMetadataConesearch struct {
	results []conesearch.MetadataResult
}

func (s swiftMetadataConesearch) FindMetadataByConesearch(float64, float64, float64, int, string) ([]conesearch.MetadataResult, error) {
	return s.results, nil
}

type unusedExternalLightcurveClient struct{}

func (unusedExternalLightcurveClient) FetchLightcurve(float64, float64, float64, int) lightcurve.ClientResult {
	return lightcurve.ClientResult{}
}

func TestLightcurveSwiftHTTPEndpoint(t *testing.T) {
	queries := testutils.CatalogDB(t)
	require.NoError(t, queries.InsertSwiftDetection(t.Context(), repository.InsertSwiftDetectionParams{
		DetectionID: "detection-1", LsxpsID: "lsxps-1", Rate: 0.003535,
		RatePos: 0.0004546, RateNeg: -0.0006223, Mjd: 59000,
	}))
	service, err := lightcurve.New(
		[]lightcurve.Source{{Catalog: "ztf", Client: unusedExternalLightcurveClient{}}},
		swiftMetadataConesearch{results: []conesearch.MetadataResult{{
			Catalog: "Swift",
			Data:    []conesearch.MetadataExtended{{Metadata: repository.Metadata{ID: "lsxps-1", Catalog: "swift"}}},
		}}},
		queries,
	)
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/v1/lightcurve", (&API{lightcurveService: service}).Lightcurve)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/lightcurve?ra=10&dec=-10&radius=0.5&catalog=%20SWIFT%20", nil)
	r.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response LightcurveResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Len(t, response.Detections, 1)
	entry := response.Detections[0]
	require.Equal(t, "swift", entry.Catalog)
	require.Equal(t, "detection-1", entry.ID)
	require.Equal(t, "lsxps-1", entry.ObjectID)
	require.Equal(t, 0.003535, entry.Mag)
	require.Equal(t, float32(0.0006223), entry.Magerr)
	require.Equal(t, 0.003535, entry.Data["rate"])
}
