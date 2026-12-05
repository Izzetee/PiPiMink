# Spec Delta: health-probes

## Purpose

Gives orchestrators, Compose and load balancers two cheap, unauthenticated endpoints: one that says the process is alive
and one that says it can serve requests because its database is reachable.

## ADDED Requirements

### Requirement: Liveness endpoint

`GET /healthz` SHALL answer `200` with the JSON body `{"status":"ok"}` without authentication and without touching the
database or any provider.

#### Scenario: Alive while the database is down

- **WHEN** the database is unreachable and a client sends `GET /healthz` without credentials
- **THEN** the response is `200` with body `{"status":"ok"}`

#### Scenario: Public even when chat requires auth

- **WHEN** `REQUIRE_AUTH_FOR_CHAT=true`, OAuth is configured and a client sends `GET /healthz` without credentials
- **THEN** the response is `200`, not `401` or a redirect

#### Scenario: Only the exact path is a probe

- **WHEN** a client sends `GET /healthz/x` or `GET /readyz/x` without credentials
- **THEN** the response is `404` and never a probe response, because only the exact probe paths are routed and public

### Requirement: Readiness endpoint

`GET /readyz` SHALL answer `200` with `{"status":"ready"}` when a database ping succeeds within 2 seconds, and `503`
with `{"status":"unavailable"}` otherwise, without authentication.

#### Scenario: Database reachable

- **WHEN** the database answers the ping
- **THEN** `GET /readyz` returns `200` with body `{"status":"ready"}`

#### Scenario: Database unreachable

- **WHEN** the database ping fails or exceeds 2 seconds
- **THEN** `GET /readyz` returns `503` with body `{"status":"unavailable"}`

### Requirement: Probe responses reveal nothing

Probe responses SHALL contain only the status field: no error text, connection string, host name, version or model data.

#### Scenario: Failure detail stays in the log

- **WHEN** the database ping fails with an error that contains the database host
- **THEN** the `/readyz` body is exactly `{"status":"unavailable"}` and the error appears only in the server log

### Requirement: Probes outside the access log

Requests to `/healthz` and `/readyz` SHALL NOT be written to the request access log.

#### Scenario: Probe not logged

- **WHEN** a client sends `GET /healthz`
- **THEN** the access log has no line for that request
