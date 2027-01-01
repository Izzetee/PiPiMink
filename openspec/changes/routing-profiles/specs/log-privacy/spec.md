# Spec Delta: log-privacy

## ADDED Requirements

### Requirement: Preview prompts and user identity stay transient

The prompt and system text of `POST /admin/routing/preview` and the `user` value of `POST /v1/route` and of a preview
SHALL reach no log line, no database row, no audit entry and no error response. The preview answer MAY name the
category, the profile and the models.

#### Scenario: Preview marker

- **WHEN** a preview with the marker `ZQX-MARKER-23` in `prompt`, `system` and `user` is answered, and a malformed
  preview body with the marker is rejected
- **THEN** neither the captured log, the audit entries nor the error body contain the marker
  (`cmd/server/routing_privacy_test.go`)

#### Scenario: User value in a callout

- **WHEN** `POST /v1/route` is answered for `user` `ZQX-MARKER-23`, once with and once without a matching user subject
- **THEN** the captured log of the router, its decision batch and its metrics do not contain the marker
  (`router/service/tests/privacy.rs`)
