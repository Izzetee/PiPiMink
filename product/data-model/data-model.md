# Data model

Entities as the console sees them. The console type files named in each section spec hold the exact shapes; this file
only names the entities and how they relate.

## Entities

- **Model** (`model-dashboard`): name, provider (its source), status (`discovered`, `tagged`, `enabled`), enabled flag,
  reasoning flag, tags, benchmark scores per category, average response time, last update. Identified by name and
  provider.
- **Model tags** (part of Model): `strengths` and `weaknesses`, lists of short capability labels written by the model
  itself during tagging.
- **Provider** (`provider-management`): name, type (`openai-compatible`, `openai-responses`, `anthropic`), base URL, name of
  the environment variable holding its API key, timeout, optional rate limit in seconds, enabled flag, model count, last
  connectivity test (time, result, latency).
- **Model config** (`provider-management`): per-model override of a provider: name, chat path, API key variable, type,
  base URL, enabled flag. Used when each deployment has its own endpoint.
- **Benchmark task** (`config-and-benchmarks`): name, category, prompt, scoring method (`llm-judge`, `deterministic`,
  `format`), judge criteria and strictness (judge), expected answer (deterministic), enabled and built-in flags,
  result count.
- **Benchmark result** (`config-and-benchmarks`, `model-dashboard`): task, model, score, latency, time, optional model
  response.
- **Tagging prompts** (`config-and-benchmarks`): system prompt and two user prompts (with and without a system role).
- **Routing decision** (`analytics`): time, prompt, analysed tags with relevance, selected model and provider, reason,
  evaluator model and time, cache hit, latency, status (`success`, `error`), caller (anonymous or a user).
- **Setting** (`settings`): key, value, input type, label, description, required flag, validation, category.
- **API key** (`settings`): environment variable name, provider, masked value, last update. The value is never shown.
- **Auth provider** (`auth`): type (`oauth`; `ldap` is not available yet), status, issuer, client, scopes, redirect,
  auto-provision flag, last verified.
- **User** (`auth`): name, email, role (`admin`, `user`; the only roles the server knows), auth source (`oauth`, `ldap`, `local`), groups, last login,
  request count, token usage.
- **Group** (`auth`): name, source, member count, role, routing rules, last sync.
- **Routing rule** (`auth`): type (`allow_all`, `allow_providers`, `deny_providers`, `allow_models`, `deny_models`),
  providers or models, description.
- **Audit entry** (`auth`): time, actor, action, target, details, optional reason.
- **API token** (shell, `auth`): a user-scoped bearer token created over the API; the value is shown once. The console
  has no token screen.

## Relations

- A provider has zero or more models (discovered or listed) and zero or more model configs.
- A model has tags, and zero or more benchmark results (many per task: every benchmark run adds a result; nothing
  keeps one per model and task).
- A routing decision refers to one selected model and, when the caller signed in, one user.
- A user belongs to groups; a group has routing rules that limit providers or models.
- A setting or an API key refers to a provider through its environment variable name.
