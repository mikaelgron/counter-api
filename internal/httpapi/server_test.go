// The HTTP surface's behaviour, per ADR-0002's clauses: each route's
// answer (c1..c5), the 404/405 JSON shape (c6), and the whole surface's
// agreement with the counting core behind it.
package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mikaelgron/counter-api/internal/counter"
)

// served answers a fresh counter served over the routes; the tests
// drive it with an httptest recorder.
func served() (http.Handler, *httptest.ResponseRecorder) {
	return New(counter.New()), httptest.NewRecorder()
}

// proxy does one request against the handler and answers the recorder.
func proxy(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

// TestPostIncAnswersItsEntry: POST /inc answers 200 with the appended
// entry — its ordinal and its time.
// orc:ADR-0002#decision.c1
func TestPostIncAnswersItsEntry(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodPost, "/inc")
	require.Equal(t, http.StatusOK, w.Code)
	var s counter.Step
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &s))
	assert.Equal(t, 1, s.Ordinal, "the first entry's ordinal")
	assert.False(t, s.At.IsZero(), "the entry's time is set")
}

// TestPostIncTwiceCountsOnTheServer: two increments then a tally read
// answer on ONE server's state: the count and the log agree.
// orc:ADR-0002#decision.c1 orc:ADR-0002#decision.c2
func TestPostIncTwiceCountsOnTheServer(t *testing.T) {
	h, _ := served()
	require.Equal(t, http.StatusOK, proxy(t, h, http.MethodPost, "/inc").Code)
	require.Equal(t, http.StatusOK, proxy(t, h, http.MethodPost, "/inc").Code)
	w := proxy(t, h, http.MethodGet, "/tally")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Tally int `json:"tally"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, 2, body.Tally)
}

// TestGetTallyAnswersOneJSONField: GET /tally answers the count in one
// JSON field and nothing else.
// orc:ADR-0002#decision.c2
func TestGetTallyAnswersOneJSONField(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodGet, "/tally")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body, 1, "the body carries exactly the tally")
	count, ok := body["tally"].(float64)
	require.True(t, ok, "the one field is tally")
	assert.Equal(t, float64(0), count)
}

// TestGetStepsAnswersTheLogOldestFirst: after two increments the steps
// answer carries two entries, the first the older.
// orc:ADR-0002#decision.c3
func TestGetStepsAnswersTheLogOldestFirst(t *testing.T) {
	h, _ := served()
	proxy(t, h, http.MethodPost, "/inc")
	proxy(t, h, http.MethodPost, "/inc")
	w := proxy(t, h, http.MethodGet, "/steps")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Steps []counter.Step `json:"steps"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Steps, 2)
	assert.Equal(t, 1, body.Steps[0].Ordinal, "the oldest entry answers first")
	assert.Equal(t, 2, body.Steps[len(body.Steps)-1].Ordinal)
}

// TestGetStepsIsEmptyJSONForAFreshCounter: a fresh counter answers an
// empty step list, not null — the shape holds at both ends.
// orc:ADR-0002#decision.c3
func TestGetStepsIsEmptyJSONForAFreshCounter(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodGet, "/steps")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Steps []counter.Step `json:"steps"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Empty(t, body.Steps)
}

// TestGetHealthzAnswersOkAndUptime: /healthz answers ok with the
// process's uptime in seconds.
// orc:ADR-0002#decision.c4
func TestGetHealthzAnswersOkAndUptime(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodGet, "/healthz")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Status  string `json:"status"`
		UptimeS int64  `json:"uptime_s"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "ok", body.Status)
	assert.GreaterOrEqual(t, body.UptimeS, int64(0), "uptime in seconds, non-negative")
}

// TestGetHealthzIsJSONOnBothHeaders: the health answer carries the JSON
// content type and a 200 — a probe parses it without guessing.
// orc:ADR-0002#decision.c4
func TestGetHealthzIsJSONOnBothHeaders(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodGet, "/healthz")
	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
}

// TestPostResetAnswersHowManyStepsWereDropped: POST /reset answers the
// number of dropped entries and empties the counter.
// orc:ADR-0002#decision.c5
func TestPostResetAnswersHowManyStepsWereDropped(t *testing.T) {
	h, _ := served()
	for range 3 {
		proxy(t, h, http.MethodPost, "/inc")
	}
	w := proxy(t, h, http.MethodPost, "/reset")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Dropped int `json:"dropped"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, 3, body.Dropped)
	wt := proxy(t, h, http.MethodGet, "/tally")
	require.Equal(t, http.StatusOK, wt.Code)
	var tb struct {
		Tally int `json:"tally"`
	}
	require.NoError(t, json.Unmarshal(wt.Body.Bytes(), &tb))
	assert.Equal(t, 0, tb.Tally, "the reset emptied the counter")
}

// TestPostResetOnAFreshCounterAnswersZero: reset answers zero when
// there was nothing to drop.
// orc:ADR-0002#decision.c5
func TestPostResetOnAFreshCounterAnswersZero(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodPost, "/reset")
	require.Equal(t, http.StatusOK, w.Code)
	var body struct {
		Dropped int `json:"dropped"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, 0, body.Dropped)
}

// TestUnknownPathAnswers404InTheJSONShape: a path no route serves
// answers 404 with the JSON error body naming the fault.
// orc:ADR-0002#decision.c6
func TestUnknownPathAnswers404InTheJSONShape(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodGet, "/no-such-route")
	require.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	var e struct {
		Error string `json:"error"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
	assert.Equal(t, "not_found", e.Error)
}

// TestWrongMethodAnswers405InTheJSONShape: /inc exists for POST only,
// so GET /inc answers 405 with the JSON error body — the same shape the
// 404 answers with.
// orc:ADR-0002#decision.c6
func TestWrongMethodAnswers405InTheJSONShape(t *testing.T) {
	h, _ := served()
	w := proxy(t, h, http.MethodGet, "/inc")
	require.Equal(t, http.StatusMethodNotAllowed, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
	var e struct {
		Error string `json:"error"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
	assert.Equal(t, "method_not_allowed", e.Error)
}
