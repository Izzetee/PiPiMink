# Spec Delta: design-os

## MODIFIED Requirements

### Requirement: One section per console area

Every top-level console route SHALL map to exactly one section directory under `product/sections/` that contains a
`spec.md`, and every section directory SHALL map to at least one route or to the setup and login screens.

#### Scenario: New route without a section

- **WHEN** a route is added to the console router and no section maps to it
- **THEN** the Design OS consistency test fails and names the route

#### Scenario: Current console

- **WHEN** the test runs against the routes `gateway`, `routing`, `models`, `providers`, `config`, `settings`,
  `analytics`, `users`, `tokens` and the setup and login screens
- **THEN** it passes with the sections `gateway`, `routing-profiles`, `model-dashboard`, `provider-management`,
  `config-and-benchmarks`, `settings`, `analytics`, `auth`, `api-tokens` and `setup`
