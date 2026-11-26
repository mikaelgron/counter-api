// Counter-api serves the counter over HTTP (docs/adr/…, ADR-0002): a
// self-contained counting core with a step log, behind five routes.
// orc:ADR-0002#decision.c1 orc:ADR-0002#decision.c2 orc:ADR-0002#decision.c3 orc:ADR-0002#decision.c4 orc:ADR-0002#decision.c5
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/mikaelgron/counter-api/internal/counter"
	"github.com/mikaelgron/counter-api/internal/httpapi"
)

// main listens on the port the PORT environment variable names and
// serves the counter there. PORT unset, or not a port number, serves on
// 8080 (ADR-0002's seventh clause).
// orc:ADR-0002#decision.c7
func main() {
	srv := httpapi.New(counter.New())
	log.Printf("counter-api listening on %s", port())
	log.Fatal(http.ListenAndServe(port(), srv))
}

// port answers ":<PORT>" for a valid PORT environment variable, 8080
// for anything else — a number out of range, empty or not a number
// falls back to 8080 with no failure.
// orc:ADR-0002#decision.c7
func port() string {
	p := os.Getenv("PORT")
	if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
		return ":" + strconv.Itoa(n)
	}
	return ":8080"
}
