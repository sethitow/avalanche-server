package apiv3

import (
	"avalancheserver/internal/aaa_api"
	"avalancheserver/internal/aaa_api/mocks"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetForecastOffSeason(t *testing.T) {
	requester := mocks.NewRequester(t)
	controller := APIv3Controller{Requester: requester}

	file, err := os.Open("../aaa_api/testdata/offseason_sac.json")
	assert.Nil(t, err)
	defer file.Close()

	decoder := json.NewDecoder(file)
	aaaResponse := aaa_api.Root{}
	err = decoder.Decode(&aaaResponse)
	assert.Nil(t, err)
	requester.On("GetForecastByCenter", "SAC").Return(aaaResponse, nil)

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	r.GET("/v2/forecast/:center", controller.GetForecast)
	c.Request, _ = http.NewRequest(http.MethodGet, "/v2/forecast/SAC", bytes.NewBuffer([]byte("{}")))

	r.ServeHTTP(w, c.Request)

	assert.Equal(t, http.StatusOK, w.Code)

	responseDecoder := json.NewDecoder(w.Body)
	response := Envelope[Response]{}
	err = responseDecoder.Decode(&response)
	assert.Nil(t, err)
	assert.Equal(t, ResponseStatusSuccess, response.Status)

	assert.Equal(t, Response{
		MostSevereDangerLevel: -1,
		MostSevereAreaName:    "",
		Areas: []ForecastArea{
			{Name: "Central Sierra Nevada",
				DangerLevel:  -1,
				TravelAdvice: "Watch for signs of unstable snow such as recent avalanches, cracking in the snow, and audible collapsing. Avoid traveling on or under similar slopes.",
				OffSeason:    true}},
	},
		response.Data)
}

func TestGetForecastAAAAPIError(t *testing.T) {
	requester := mocks.NewRequester(t)
	controller := APIv3Controller{Requester: requester}

	aaaResponse := aaa_api.Root{}
	requester.On("GetForecastByCenter", "SAC").Return(aaaResponse, aaa_api.ErrUpstreamAPIError)

	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)

	r.GET("/v2/forecast/:center", controller.GetForecast)
	c.Request, _ = http.NewRequest(http.MethodGet, "/v2/forecast/SAC", bytes.NewBuffer([]byte("{}")))

	r.ServeHTTP(w, c.Request)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	responseDecoder := json.NewDecoder(w.Body)
	response := EnvelopeError{}
	err := responseDecoder.Decode(&response)
	assert.Nil(t, err)
	assert.Equal(t, EnvelopeError{
		Status:  ResponseStatusError,
		Message: "error from Avalanche.org",
	}, response)
}

func getForecast(t *testing.T, features ...aaa_api.Feature) *httptest.ResponseRecorder {
	requester := mocks.NewRequester(t)
	requester.On("GetForecastByCenter", "CAAC").Return(aaa_api.Root{Features: features}, nil)
	controller := APIv3Controller{Requester: requester}

	w := httptest.NewRecorder()
	_, r := gin.CreateTestContext(w)
	r.GET("/v3/forecast/:center", controller.GetForecast)
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/v3/forecast/CAAC", nil))
	return w
}

func TestGetForecastUnratedAreaWithoutDates(t *testing.T) {
	w := getForecast(t,
		aaa_api.Feature{Properties: aaa_api.Properties{Name: "Juneau", DangerLevel: -1}},
		aaa_api.Feature{Properties: aaa_api.Properties{
			Name:        "Douglas Island",
			DangerLevel: 3,
			StartDate:   "2026-12-26T16:00:00",
			EndDate:     "2026-12-27T20:59:00",
		}},
	)

	assert.Equal(t, http.StatusOK, w.Code)
	response := Envelope[Response]{}
	assert.Nil(t, json.NewDecoder(w.Body).Decode(&response))
	assert.Equal(t, Response{
		MostSevereDangerLevel: 3,
		MostSevereAreaName:    "Douglas Island",
		Areas: []ForecastArea{
			{Name: "Juneau", DangerLevel: -1},
			{Name: "Douglas Island", DangerLevel: 3, UpdatedAt: 1798300800, ExpiresAt: 1798405140},
		},
	}, response.Data)
}

func TestGetForecastRatedAreaWithoutDates(t *testing.T) {
	w := getForecast(t, aaa_api.Feature{Properties: aaa_api.Properties{Name: "Juneau", DangerLevel: 3}})
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
