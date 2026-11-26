// The counting core counter-api serves: a tally that remembers every
// step with its ordinal and its time, bounded at Keep entries, safe for
// concurrent use (ADR-0002's eighth and ninth clauses).
package counter

import (
	"sync"
	"time"
)

// Keep is the most entries the step log holds: the oldest is dropped
// when a new entry would exceed it (ADR-0002's ninth clause).
// orc:ADR-0002#decision.c9
const Keep = 1000

// Step is one entry of the step log: its 1-based ordinal position and
// when the increment it records happened.
type Step struct {
	Ordinal int       `json:"ordinal"`
	At      time.Time `json:"at"`
}

// New answers a fresh counter: tally zero, log empty, ready to serve.
func New() *Counter { return &Counter{} }

// Counter counts its increments and remembers every step. The zero
// Counter is ready to use; the mutex below is what concurrent requests
// synchronize on, so a request never loses an entry or misreads the
// tally (ADR-0002's eighth clause).
// orc:ADR-0002#decision.c8
type Counter struct {
	mu   sync.Mutex
	n    int
	logs []Step
}

// Inc adds one to the tally and appends exactly one step entry, then
// answers that entry — its ordinal position and the time of its
// increment (ADR-0002's first clause).
// orc:ADR-0002#decision.c1 orc:ADR-0002#decision.c8
func (c *Counter) Inc() Step {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	s := Step{Ordinal: c.n, At: time.Now().UTC()}
	c.logs = append(c.logs, s)
	if len(c.logs) > Keep {
		c.logs = c.logs[len(c.logs)-Keep:]
	}
	return s
}

// Tally answers how many times Inc has been called. It holds the mutex
// too: a concurrent increment is either counted or not, never half.
// orc:ADR-0002#decision.c2 orc:ADR-0002#decision.c8
func (c *Counter) Tally() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// Steps answers the step log, oldest first: a copy, never the slice
// underneath, so a caller cannot rewrite the log through it (ADR-0002's
// third clause).
// orc:ADR-0002#decision.c3
func (c *Counter) Steps() []Step {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Step, len(c.logs))
	copy(out, c.logs)
	return out
}

// Reset empties the counter — tally and step log both — and answers how
// many steps it dropped (ADR-0002's fifth clause).
// orc:ADR-0002#decision.c5
func (c *Counter) Reset() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	dropped := len(c.logs)
	c.n = 0
	c.logs = nil
	return dropped
}
