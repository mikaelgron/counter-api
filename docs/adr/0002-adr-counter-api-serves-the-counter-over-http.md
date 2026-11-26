# ADR-0002: counter-api serves the counter over HTTP

---

- **Status**: Accepted
- **Author(s)**: Mikael Grön
- **Created**: 2026-11-26
- **Deciders**: Mikael Grön
- **Supersedes**: N/A
- **Superseded by**: N/A

---

## 1. Context

The counting member answers "how many" in one number and "what happened"
in its step log, inside one process. A consumer that is not Go, or not
in the same process — a probe, a dashboard, another service — has no
way to reach either answer. A service that exposes the counter over
HTTP lets any consumer with a network reach count and read the log,
without the counter growing a second protocol for each consumer.

## 2. Decision

Counter-api serves the counting core over five routes.

POST /inc MUST add exactly one entry to the step log and MUST answer
with that entry, its ordinal position and the time of its increment.
GET /tally MUST answer the number of increments in one JSON field.
GET /steps MUST answer the step log in order, oldest first, every entry
carrying its ordinal position and its time.
GET /healthz MUST answer ok and the process's uptime in seconds.
POST /reset MUST empty the tally with the log and MUST answer how many
entries were dropped.
A request for a path no route serves MUST answer 404, and a request
whose method the path does not serve MUST answer 405, both with a JSON
error body naming the fault.
The service MUST listen on the port the PORT environment variable names
and MUST fall back to port 8080 when it names none or an unusable one.
Every increment MUST hold the counter's mutex so concurrent requests
never lose an entry or misread the tally.
The step log MUST hold at most 1000 entries, keeping the most recent.

## 3. Alternatives Considered

- Serving the loop demo's own counter type as a dependency, over the
  network, by importing it as a library. The counting member's live
  code lives in the system's code store, not in its import repo, and an
  import of a git path that moves under it breaks builds for a library
  consumer.

- One route answering every verb with the body naming the action. The
  verbs carry the meaning on their own; re-deriving the verb from a body
  field puts the meaning in two places.

- cin, tally and steps served by one generic "state" route with a query
  parameter. The route name says nothing then, and the counter grows a
  query language instead of five fixed names.

## 4. Consequences

The service owns its counting core: a tally, a step log with its
ordinals and times, and the bounded log that keeps the most recent
entry. The routes carry no session and no persistence beyond the
process: a restart answers an empty counter, and a consumer that needs
durable counts keeps its own copy. The error shape is JSON for every
branch, so no consumer parses two formats. The concurrency is a mutex,
not a channel per route, which keeps one lock's ordering honest but
serializes increments; the counter is not sharded.
