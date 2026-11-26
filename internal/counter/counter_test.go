// The counting core's behaviour, per ADR-0002's clauses: the increment
// and its entry (c1), the tally (c2), the oldest-first log (c3), the
// reset (c5), concurrency losing nothing (c8) and the 1000-entry bound
// (c9).
package counter

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIncAppendsTheEntryAndAnswersIt: one increment answers its entry —
// ordinal 1 for the first — and appends exactly one entry.
// orc:ADR-0002#decision.c1
func TestIncAppendsTheEntryAndAnswersIt(t *testing.T) {
	var c Counter
	s := c.Inc()
	assert.Equal(t, 1, s.Ordinal, "the first entry's ordinal")
	assert.False(t, s.At.IsZero(), "the entry's time is set")
	require.Len(t, c.Steps(), 1, "exactly one entry was appended")
}

// TestIncTwiceCountsOrdinals: the second increment receives ordinal 2,
// and the log holds the two entries in call order.
// orc:ADR-0002#decision.c1 orc:ADR-0002#decision.c3
func TestIncTwiceCountsOrdinals(t *testing.T) {
	var c Counter
	c.Inc()
	second := c.Inc()
	assert.Equal(t, 2, second.Ordinal, "the second entry's ordinal")
	steps := c.Steps()
	require.Len(t, steps, 2, "two entries in the log")
	assert.Equal(t, 1, steps[0].Ordinal)
	assert.Equal(t, 2, steps[1].Ordinal)
}

// TestTallyAnswersTheCount: the tally answers the number of increments.
// orc:ADR-0002#decision.c2
func TestTallyAnswersTheCount(t *testing.T) {
	var c Counter
	for range 3 {
		c.Inc()
	}
	assert.Equal(t, 3, c.Tally())
}

// TestTallyAnswersZeroForAFreshCounter: a fresh counter answers zero —
// the zero value is a working counter, no constructor or warm-up.
// orc:ADR-0002#decision.c2
func TestTallyAnswersZeroForAFreshCounter(t *testing.T) {
	var c Counter
	assert.Equal(t, 0, c.Tally())
	assert.Empty(t, c.Steps())
}

// TestStepsAnswersOldestFirst: three increments answer ordinals in
// call order, oldest first.
// orc:ADR-0002#decision.c3
func TestStepsAnswersOldestFirst(t *testing.T) {
	var c Counter
	for range 3 {
		c.Inc()
	}
	require.Len(t, c.Steps(), 3)
	assert.Equal(t, []int{1, 2, 3}, []int{c.Steps()[0].Ordinal, c.Steps()[1].Ordinal, c.Steps()[2].Ordinal})
}

// TestStepsIsACopy: rewriting the returned slice does not touch the
// log underneath — callers get a copy, never the counter's own.
// orc:ADR-0002#decision.c3
func TestStepsIsACopy(t *testing.T) {
	var c Counter
	c.Inc()
	steps := c.Steps()
	steps[0].Ordinal = 99
	assert.NotEqual(t, 99, c.Steps()[0].Ordinal, "the returned slice is a copy")
}

// TestResetDropsTheLogAndAnswersItsLength: reset empties tally and log
// and answers how many steps were dropped.
// orc:ADR-0002#decision.c5
func TestResetDropsTheLogAndAnswersItsLength(t *testing.T) {
	var c Counter
	for range 3 {
		c.Inc()
	}
	assert.Equal(t, 3, c.Reset(), "dropped three steps")
	assert.Equal(t, 0, c.Tally())
	assert.Empty(t, c.Steps())
}

// TestResetOnAFreshCounterAnswersZero: a reset that has nothing to
// drop answers zero and stays well-formed.
// orc:ADR-0002#decision.c5
func TestResetOnAFreshCounterAnswersZero(t *testing.T) {
	var c Counter
	assert.Equal(t, 0, c.Reset())
	assert.Equal(t, 0, c.Tally())
}

// TestLogHoldsAtMostThousandEntries: 1005 increments keep the log at
// the 1000-entry bound.
// orc:ADR-0002#decision.c9
func TestLogHoldsAtMostThousandEntries(t *testing.T) {
	var c Counter
	for range Keep + 5 {
		c.Inc()
	}
	assert.Equal(t, Keep, len(c.Steps()), "the log holds at most Keep entries")
}

// TestLogKeepsTheMostRecentEntries: over the bound, the kept entries
// are the most recent — ordinals 6..1005 for 1005 increments.
// orc:ADR-0002#decision.c9 orc:ADR-0002#decision.c3
func TestLogKeepsTheMostRecentEntries(t *testing.T) {
	var c Counter
	for range Keep + 5 {
		c.Inc()
	}
	steps := c.Steps()
	require.Len(t, steps, Keep)
	first, last := steps[0], steps[len(steps)-1]
	assert.Equal(t, 6, first.Ordinal, "the oldest kept entry is the sixth")
	assert.Equal(t, Keep+5, last.Ordinal, "the newest entry is kept")
}

// TestConcurrentIncrementsLoseNothing: increments from many goroutines
// every land in the log — the mutex holds the count and the log whole.
// orc:ADR-0002#decision.c8
func TestConcurrentIncrementsLoseNothing(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 40 {
				c.Inc()
			}
		}()
	}
	wg.Wait()
	assert.Equal(t, 50*40, c.Tally(), "no increment was lost")
}

// TestConcurrentStepsAndTallyReaders: readers of the log and the tally
// run beside increments without a torn read — the -race build of this
// suite is the witness.
// orc:ADR-0002#decision.c8
func TestConcurrentStepsAndTallyReaders(t *testing.T) {
	var c Counter
	stop := make(chan struct{})
	var readers sync.WaitGroup
	for range 4 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if c.Tally() < 0 {
					return
				}
				if len(c.Steps()) > Keep+1 {
					return
				}
			}
		}()
	}
	for range 500 {
		c.Inc()
	}
	close(stop)
	readers.Wait()
	assert.Equal(t, 500, c.Tally())
}
