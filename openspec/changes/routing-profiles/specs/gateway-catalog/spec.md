# Spec Delta: gateway-catalog

## MODIFIED Requirements

### Requirement: Catalog fetch and classification

A refresh SHALL `GET <base_url>/v1/models` with `Authorization: Bearer <key>` when the provider has a key, read at most
4 MiB and 5000 entries, and classify each `data[].id`: matching `^[A-Za-z0-9][A-Za-z0-9._:/@+-]{0,199}$` after removing
`*` and containing `*` → not discoverable; not matching it → invalid; listed in `GATEWAY_CATALOG_EXCLUDE` or the name
of a routing profile → excluded; otherwise concrete. Duplicates SHALL count once.

#### Scenario: Classification fixture

- **WHEN** the stub gateway serves `cmd/server/testdata/gateway/v1-models.json` with ids `backend/model-a`,
  `backend/model-b`, `backend/model-a`, `provider/*`, `auto`, `bad name` and `x"y` and one element without `id`
- **THEN** concrete is `backend/model-a`, `backend/model-b`; not discoverable is `provider/*`; excluded is `auto`;
  invalid count is 3 (`internal/llm/gateway_catalog_test.go`)

#### Scenario: Profile names excluded

- **WHEN** profiles `auto-coding` and `auto-cheap` exist and the gateway lists both names next to concrete models
- **THEN** both are excluded and never registered (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Gateway key sent

- **WHEN** the gateway provider's `api_key_env` names a variable holding `test-key`
- **THEN** the stub receives `Authorization: Bearer test-key` on `GET /v1/models`

#### Scenario: Fetch errors

- **WHEN** the stub answers `500`, answers a non-JSON body, answers a JSON array, answers more than 4 MiB, does not
  answer within the provider timeout, or the address refuses the connection
- **THEN** the error code is `http_status` (with status 500), `bad_response`, `bad_response`, `too_large`, `timeout` and
  `unreachable`, and no error message contains the response body

### Requirement: Catalog issues

Once a refresh has succeeded, the status SHALL list, sorted by kind, profile and model, each stored profile's model,
default model and fallback model not in the catalog (`profile_model_not_in_catalog`, `default_model_not_in_catalog`,
`fallback_model_not_in_catalog`), and the selection or judge model when its provider is the gateway and it is not in
the catalog. The catalog is the gateway source's available models.

#### Scenario: Profile validation

- **WHEN** a stored profile allows `backend/model-a`, `backend/old` and default `backend/gone`, has fallback
  `backend/safe`, and the catalog holds `backend/model-a` and `backend/model-b`
- **THEN** issues are `default_model_not_in_catalog` for `backend/gone`, `fallback_model_not_in_catalog` for
  `backend/safe` and `profile_model_not_in_catalog` for `backend/old`, and `pipimink_gateway_catalog_issues` is 3
  (`cmd/server/gateway_catalog_test.go`)

#### Scenario: Judge and selection model

- **WHEN** the gateway is the selection provider and `MODEL_SELECTION_MODEL` is not in the catalog
- **THEN** the issues contain `selection_model_not_in_catalog` and `judge_model_not_in_catalog` with that model name
