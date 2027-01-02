# Proposal: benchmark-v2 (plan only)

## Why

The 2.0 router (`router-decision-api`) picks models by PiPiMink's own benchmark scores. Today those scores cannot carry
that weight: every failed judgement is stored as a real score 0 (`internal/benchmark/scorer.go:69-180`), one judge
decides everything and may rate its own family (`suite.go:55`), each task is asked once, an interrupted run leaves no
trace, and tasks in the operator's own categories never reach the router. The benchmark is **subjective on purpose**: it
measures how well an answer meets the operator's expectation. This change makes that yardstick reliable without
replacing it.

## What Changes

- **The operator's expectation is the judges' only measure** (design "First rule"): they get it word for word and must
  ignore their own taste. His own checks by code count beside it, exactly as written. PiPiMink gives hints; it
  never adds, removes, rewrites or reweights tasks by itself.
- **A failure is "no result", never 0**: judgements are repeated, causes are shown, every run ends as `complete`,
  `incomplete` or `interrupted`, and an incomplete category does not count for the router.
- **A panel of up to three judges** from different vendor families; no judge rates its own family; every model is
  compared on the same footing by a stated correction.
- **More exact tasks**: free text "what I expect", a good and a bad example, a weight per criterion, checks done by code;
  the judge quotes a passage before it scores.
- **Own categories count fully**, also in the router, by words the operator confirms. Example prompts stay in the Go
  service.
- **At least two answers per task**, a mean with an interval, and one rule for "equal": then speed, then cost decide.
- **The self interview no longer decides**: capability tags are the last tie-break before the name. Vendor family,
  context length, tools and images become operator-correctable facts.
- **The operator checks the judges** on his own tasks (blind comparison, score correction) and sees their agreement.
- **Old and new results are never mixed in the router**; old ones stay readable. New models are "not measured" with one
  action to measure them. Calls and tokens are estimated before a run, with a limit.
- **14 new built-in tasks** (harder ones and German ones), switched off on existing installations.

Out of scope: a public benchmark or general quality test; running generated code (design D13); a router filter by context
length, tools or images; prompts or answers from real traffic as tasks; pairwise judging; a stop button for a running
run; changes of the 180-day rule.

## Capabilities

### New Capabilities

- `benchmark`: tasks, judges, runs, evaluation, evidence for the router and operator review.

### Modified Capabilities

None among the archived specs. Specs of open changes are corrected in place (design "Edits of neighbouring changes").

## Impact

- Code: `internal/benchmark/`, `internal/database/`, `cmd/server/` (benchmark, config, model handlers, scheduler), later
  `web/console/` (milestone M5, design gate).
- Database schema: additive migration 2 (`00002_benchmark_v2.sql`): five columns on `benchmark_task_configs`, ten new
  tables; the later 2.0 migrations move to 3, 4, 5 and 6 (`dev-seed` takes 3).
- HTTP API: new admin paths below `/admin/benchmark/` and `/admin/model-facts`; additive fields on existing benchmark and
  model endpoints; `POST /models/benchmark`, reset and delete of a model may answer `409`. **Changed:**
  `GET /models/{name}/benchmark-results` gives the field `response` only to admins, old results included, and saving a
  task has size limits (`400 task_too_large`, `413` above 1 MiB); a larger stored task stays usable.
- Environment variable names: none. `BENCHMARK_JUDGE_PROVIDER` and `BENCHMARK_JUDGE_MODEL` stay the fallback panel.
- `providers.json` fields: none. Docker image: none.
- Router: schema 1 gets `margin`, a latency per category and `categories` before it is ever built; no router code is
  written here.
