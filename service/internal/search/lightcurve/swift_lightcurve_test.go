package lightcurve

import (
	"errors"
	"testing"

	"github.com/dirodriguezm/xmatch/service/internal/repository"
	"github.com/dirodriguezm/xmatch/service/internal/search/conesearch"
	"github.com/dirodriguezm/xmatch/service/internal/search/lightcurve/swift"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func metadataGroup(catalog string, ids ...string) conesearch.MetadataResult {
	data := make([]conesearch.MetadataExtended, len(ids))
	for i, id := range ids {
		data[i] = conesearch.MetadataExtended{Metadata: repository.Metadata{ID: id, Catalog: catalog}}
	}
	return conesearch.MetadataResult{Catalog: catalog, Data: data}
}

func TestGetLightcurveSwiftOnlyUsesOneBatchRepositoryCall(t *testing.T) {
	conesearchMock := NewMockConesearchService(t)
	repoMock := NewMockXwaveLightcurveRepository(t)
	externalMock := NewMockExternalClient(t)

	conesearchMock.EXPECT().FindMetadataByConesearch(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "swift").Return([]conesearch.MetadataResult{
		metadataGroup("SwIfT", "object-1", "object-2"),
	}, nil).Once()
	repoMock.EXPECT().FindSwiftDetectionsByObjectIDs(mock.Anything, []string{"object-1", "object-2"}).Return([]repository.SwiftDetection{{
		DetectionID: "det-1", LsxpsID: "object-1", Rate: 0.003535, RatePos: 0.0004546, RateNeg: -0.0006223, Mjd: 59000,
	}}, nil).Once()

	service, err := New([]Source{{Catalog: "ztf", Client: externalMock}}, conesearchMock, repoMock)
	require.NoError(t, err)
	result, err := service.GetLightcurve(10, -10, 0.5, 10, "swift")
	require.NoError(t, err)
	require.Len(t, result.Detections, 1)
	detection, ok := result.Detections[0].(swift.Detection)
	require.True(t, ok)
	require.Equal(t, "det-1", detection.GetId())
	require.Equal(t, "object-1", detection.GetObjectId())
	require.Equal(t, 59000.0, detection.GetMjd())
	require.Equal(t, 0.003535, detection.GetBrightness())
	require.Equal(t, float32(0.0006223), detection.GetBrightnessError())
}

func TestGetLightcurveAllOnlyPassesSwiftMetadataIDsToSwiftRepository(t *testing.T) {
	conesearchMock := NewMockConesearchService(t)
	repoMock := NewMockXwaveLightcurveRepository(t)
	externalMock := NewMockExternalClient(t)

	conesearchMock.EXPECT().FindMetadataByConesearch(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "all").Return([]conesearch.MetadataResult{
		metadataGroup("swift", "swift-only"),
		metadataGroup("gaia", "collision-id", "gaia-only"),
		metadataGroup("SWIFT", "second-swift"),
	}, nil).Once()
	externalMock.EXPECT().FetchLightcurve(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(ClientResult{
		Lightcurve: Lightcurve{Detections: []LightcurveObject{TestDetection{ID: "external", ObjectId: "collision-id"}}},
	}).Once()
	repoMock.EXPECT().FindSwiftDetectionsByObjectIDs(mock.Anything, []string{"swift-only", "second-swift"}).Return([]repository.SwiftDetection{{
		DetectionID: "swift-det", LsxpsID: "swift-only",
	}}, nil).Once()

	service, err := New([]Source{{Catalog: "ztf", Client: externalMock, Filter: DummyLightcurveFilter}}, conesearchMock, repoMock)
	require.NoError(t, err)
	result, err := service.GetLightcurve(10, -10, 0.5, 10, "all")
	require.NoError(t, err)
	require.Len(t, result.Detections, 2)
}

func TestGetLightcurveNonSwiftMetadataDoesNotQuerySwiftRepository(t *testing.T) {
	conesearchMock := NewMockConesearchService(t)
	repoMock := NewMockXwaveLightcurveRepository(t)
	externalMock := NewMockExternalClient(t)

	conesearchMock.EXPECT().FindMetadataByConesearch(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "ztf").Return([]conesearch.MetadataResult{
		metadataGroup("ztf", "ztf-1"),
	}, nil).Once()
	externalMock.EXPECT().FetchLightcurve(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(ClientResult{
		Lightcurve: Lightcurve{Detections: []LightcurveObject{TestDetection{ID: "external", ObjectId: "ztf-1"}}},
	}).Once()

	service, err := New([]Source{{Catalog: "ztf", Client: externalMock, Filter: DummyLightcurveFilter}}, conesearchMock, repoMock)
	require.NoError(t, err)
	result, err := service.GetLightcurve(10, -10, 0.5, 10, "ztf")
	require.NoError(t, err)
	require.Len(t, result.Detections, 1)
}

func TestGetLightcurveSwiftMetadataWithoutIDsSkipsRepository(t *testing.T) {
	conesearchMock := NewMockConesearchService(t)
	repoMock := NewMockXwaveLightcurveRepository(t)
	conesearchMock.EXPECT().FindMetadataByConesearch(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "swift").Return([]conesearch.MetadataResult{metadataGroup("swift")}, nil).Once()

	service, err := New([]Source{{Catalog: "ztf", Client: NewMockExternalClient(t)}}, conesearchMock, repoMock)
	require.NoError(t, err)
	result, err := service.GetLightcurve(10, -10, 0.5, 10, "swift")
	require.NoError(t, err)
	require.Empty(t, result.Detections)
}

func TestGetLightcurveSwiftRepositoryErrorFailsWholeRequest(t *testing.T) {
	conesearchMock := NewMockConesearchService(t)
	repoMock := NewMockXwaveLightcurveRepository(t)
	externalMock := NewMockExternalClient(t)
	conesearchMock.EXPECT().FindMetadataByConesearch(mock.Anything, mock.Anything, mock.Anything, mock.Anything, "all").Return([]conesearch.MetadataResult{metadataGroup("swift", "swift-1")}, nil).Once()
	externalMock.EXPECT().FetchLightcurve(mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(ClientResult{Lightcurve: Lightcurve{Detections: []LightcurveObject{TestDetection{ID: "external"}}}}).Once()
	repoMock.EXPECT().FindSwiftDetectionsByObjectIDs(mock.Anything, []string{"swift-1"}).Return(nil, errors.New("database unavailable")).Once()

	service, err := New([]Source{{Catalog: "ztf", Client: externalMock, Filter: DummyLightcurveFilter}}, conesearchMock, repoMock)
	require.NoError(t, err)
	_, err = service.GetLightcurve(10, -10, 0.5, 10, "all")
	require.ErrorContains(t, err, "could not get x-wave lightcurve")
	require.ErrorContains(t, err, "database unavailable")
}

func TestNewValidatesXwaveRepositoryAndSelectSourcesRejectsUnknownCatalog(t *testing.T) {
	_, err := New([]Source{testSource(NewMockExternalClient(t))}, NewMockConesearchService(t), nil)
	require.ErrorContains(t, err, "xwaveRepository was nil")

	service, err := New([]Source{testSource(NewMockExternalClient(t))}, NewMockConesearchService(t), NewMockXwaveLightcurveRepository(t))
	require.NoError(t, err)
	_, err = service.selectSources("unknown")
	require.ErrorContains(t, err, "unsupported lightcurve catalog")
}
