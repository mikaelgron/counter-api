// The port's decision, ADR-0002's seventh clause: PORT names the port,
// 8080 is the fallback for unset and unusable values.
package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestPortFromTheEnvironment: a valid PORT answers that port, at both
// ends of the usable range.
// orc:ADR-0002#decision.c7
func TestPortFromTheEnvironment(t *testing.T) {
	t.Setenv("PORT", "8123")
	assert.Equal(t, ":8123", port())
	t.Setenv("PORT", "1")
	assert.Equal(t, ":1", port())
	t.Setenv("PORT", "8080")
	assert.Equal(t, ":8080", port())
}

// TestPortFallsBackTo8080WhenUnsetOrNotANumber: no PORT, an empty
// value and a non-numeric value all answer 8080.
// orc:ADR-0002#decision.c7
func TestPortFallsBackTo8080WhenUnsetOrNotANumber(t *testing.T) {
	t.Setenv("PORT", "")
	assert.Equal(t, ":8080", port())
	t.Setenv("PORT", "not-a-number")
	assert.Equal(t, ":8080", port())
}

// TestPortFallsBackTo8080ForUnusableNumbers: out-of-range numbers
// answer 8080 as well.
// orc:ADR-0002#decision.c7
func TestPortFallsBackTo8080ForUnusableNumbers(t *testing.T) {
	for _, p := range []string{"0", "65536", "-1"} {
		t.Setenv("PORT", p)
		assert.Equal(t, ":8080", port(), "PORT=%s", p)
	}
}
