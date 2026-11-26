// The HTTP surface of the counter: the five routes ADR-0002's decision
// names and their JSON shapes, every branch behind the counting core.
package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mikaelgron/counter-api/internal/counter"
)

// New answers a chi router serving the counter over its five routes:
// POST /inc one increment (answers its entry), GET /tally the count,
// GET /steps the step log oldest first, GET /healthz ok with the
// process's uptime, POST /reset the emptied counter (answers how many
// steps it dropped) — ADR-0002's first to fifth clauses.
// orc:ADR-0002#decision.c1 orc:ADR-0002#decision.c2 orc:ADR-0002#decision.c3 orc:ADR-0002#decision.c4 orc:ADR-0002#decision.c5
func New(c *counter.Counter) http.Handler {
	a := &api{counter: c, startedAt: time.Now()}
	r := chi.NewRouter()
	r.Post("/inc", a.inc)
	r.Get("/tally", a.tally)
	r.Get("/steps", a.steps)
	r.Get("/healthz", a.healthz)
	r.Post("/reset", a.reset)
	// A path no route serves answers 404, and a path whose method it
	// does not serve answers 405 — both with a JSON error body naming
	// what went wrong (ADR-0002's sixth clause).
	r.NotFound(a.notFound)
	r.MethodNotAllowed(a.methodNotAllowed)
	return r
}

// api holds the state the handlers share: the counter it serves and
// when the service started, for /healthz's uptime.
type api struct {
	counter   *counter.Counter
	startedAt time.Time
}

// writeJSON writes v as a JSON body with the status code, or an error
// line in the server log when the encoding fails: an answer that
// carries no body is worse than one named not written.
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// inc serves POST /inc: one increment of the counter, answered with the
// entry the increment appended — its ordinal position and its time
// (ADR-0002's first clause).
// orc:ADR-0002#decision.c1
func (a *api) inc(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.counter.Inc())
}

// tally serves GET /tally: the number of increments, the count in one
// JSON field (ADR-0002's second clause).
// orc:ADR-0002#decision.c2
func (a *api) tally(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, tallyBody{Tally: a.counter.Tally()})
}

// steps serves GET /steps: the whole step log, oldest first, every
// entry carrying its ordinal and its time (ADR-0002's third clause).
// orc:ADR-0002#decision.c3
func (a *api) steps(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, stepsBody{Steps: a.counter.Steps()})
}

// healthz serves GET /healthz: ok and the whole seconds the process
// has been up (ADR-0002's fourth clause).
// orc:ADR-0002#decision.c4
func (a *api) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthBody{Status: "ok", UptimeS: int64(time.Since(a.startedAt).Seconds())})
}

// reset serves POST /reset: the emptied counter, answered with the
// number of steps it dropped (ADR-0002's fifth clause).
// orc:ADR-0002#decision.c5
func (a *api) reset(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, resetBody{Dropped: a.counter.Reset()})
}

// notFound answers 404 with the JSON error shape for a path no route
// serves; the handler exists so the shape is JSON and not chi's empty
// plain-text default.
// orc:ADR-0002#decision.c6
func (a *api) notFound(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusNotFound, errorBody{Error: "not_found"})
}

// methodNotAllowed answers 405 with the JSON error shape for a request
// whose method the path does not serve.
// orc:ADR-0002#decision.c6
func (a *api) methodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusMethodNotAllowed, errorBody{Error: "method_not_allowed"})
}

// tallyBody is GET /tally's answer: the count and nothing else.
type tallyBody struct {
	Tally int `json:"tally"`
}

// stepsBody is GET /steps' answer: the log, and no other field.
type stepsBody struct {
	Steps []counter.Step `json:"steps"`
}

// healthBody is GET /healthz' answer: ok and the uptime in seconds.
type healthBody struct {
	Status  string `json:"status"`
	UptimeS int64  `json:"uptime_s"`
}

// resetBody is POST /reset's answer: how many steps the reset dropped
// and no other field.
type resetBody struct {
	Dropped int `json:"dropped"`
}

// errorBody is the JSON shape 404 and 405 answer with: one field
// naming what went wrong.
type errorBody struct {
	Error string `json:"error"`
}
