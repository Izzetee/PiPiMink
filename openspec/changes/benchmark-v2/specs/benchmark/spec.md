# Spec Delta: benchmark

## Purpose

Measures how well each model's answers meet the operator's own expectation, and gives the router evidence that says how
sure it is.

## ADDED Requirements

### Requirement: Operator's yardstick

Judges SHALL measure only how well an answer meets the operator's expectation. Tasks, criteria, weights, strictness,
expected answers and examples SHALL change only by a request of the operator. Hints SHALL change nothing.

#### Scenario: Expectation word for word

- **WHEN** a task has the expectation `Short. No lists. A joke is welcome.` with umlauts, line breaks and the text
  `EXPECTATION` in it, and the judge request is built
- **THEN** it contains that text byte for byte between its markers, and the fixed sentences of design D4 that tell the
  judge to ignore its own taste (`internal/benchmark/judge_prompt_test.go`)

#### Scenario: No other yardstick

- **WHEN** a judge request is built for any built-in task
- **THEN** it holds only the fixed text of design D4 and fields of that task and answer, and not the answering model,
  weights or scores; the fixed text equals D4 for each of the levels 1 to 5
  (`internal/benchmark/judge_prompt_test.go`)

#### Scenario: Nothing invented

- **WHEN** a judged task has criteria but no expectation, one only an expectation, one only checks, one nothing, a
  format task has an edited prompt without checks, and a fixed-answer task an empty expected answer
- **THEN** the first is judged by its own criteria alone, the second by `Expectation`, the third by its checks with no
  judge request; the last three are not run and have the hint `no_yardstick`, and saving the fourth switched on
  is `400 no_yardstick`, switched off it is saved (`internal/benchmark/judge_prompt_test.go`, `checks_test.go`, `cmd/server/config_handlers_test.go`)

#### Scenario: Built-in format rule

- **WHEN** a built-in format task is unedited, then gets a check with its prompt unchanged, then an edited prompt too,
  then is reset
- **THEN** it is scored by the built-in rule, twice by the check alone, and by the built-in rule
  (`internal/benchmark/checks_test.go`, `cmd/server/config_handlers_test.go`)

#### Scenario: Check against expectation

- **WHEN** a task expects `no heading` and has the check `contains` `#`, both with weight 1, and 6 answers without any
  `#` are judged with 10 points
- **THEN** each scores 0.5, the stored task is unchanged and the hint `check_conflict` names task and check; with 5 such
  answers, or 3 of 6 that pass the check, there is no hint (`internal/benchmark/checks_test.go`, `hints_test.go`)

#### Scenario: No tasks

- **WHEN** a run is started while the task table is empty, and while reading it fails
- **THEN** the answers are `409 {"error":"no_tasks"}` and `503 {"error":"tasks_unavailable"}` and no model is asked
  (`cmd/server/benchmark_runs_test.go`)

#### Scenario: Upgrade keeps edits

- **WHEN** a database with an edited, a switched-off and an own task is upgraded and the service starts twice
- **THEN** every stored field of all tasks is unchanged, and each new built-in task exists once and is switched off;
  after the same upgrade with an empty task table all built-in tasks are switched off, and a new database has 61 enabled
  ones, also when two processes migrate and start at once (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Restart of a development instance

- **WHEN** a new development instance has started, a person edits one built-in task, deletes another and deletes an example
  task of `dev-seed`, and the service starts again
- **THEN** the edit is unchanged, the deleted built-in task is back and switched off, and the example is absent
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Runs, reviews and hints change no task

- **WHEN** a run ends, 30 reviews are stored and the hints are read
- **THEN** the rows of `benchmark_task_configs`, `benchmark_categories` and `benchmark_judges` are unchanged
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Markdown stays unless asked

- **WHEN** an answer with headings and a table is judged with `strip_markdown` absent, and then true
- **THEN** the judge gets it unchanged, and then without markers but with all its text; the stored answer is unchanged
  both times (`internal/benchmark/judge_prompt_test.go`)

### Requirement: Task fields and checks by code

A task SHALL accept the optional fields and checks of design D3. A field missing in a request SHALL keep its stored value.
Checks SHALL be decided by code, and the answer score SHALL follow the formula of D3.

#### Scenario: Weighted score

- **WHEN** the example of design D3 is scored
- **THEN** the result is 0.76 within 1e-9 (`internal/benchmark/checks_test.go`)

#### Scenario: Check table

- **WHEN** each check kind gets a passing, a failing and an empty answer, and an invalid regular expression, a
  weight of 0 and of −1, a value of 1001 characters and a doubled criterion name are saved
- **THEN** each yields the listed result, the saves are `400 {"error":"invalid_check"}` and the last one `400
  {"error":"duplicate_criterion"}`
  (`internal/benchmark/checks_test.go`, `cmd/server/config_handlers_test.go`)

#### Scenario: Large task

- **WHEN** a task is saved with each text or number of criteria of design D3 one above its limit, then with a body above
  1 MiB, and a stored task with a prompt of 40000 characters is run and saved with only its expectation changed
- **THEN** the first are `400 {"error":"task_too_large"}`, the next is `413`, and the last two succeed
  (`cmd/server/config_handlers_test.go`, `cmd/server/benchmark_runs_test.go`)

#### Scenario: Old form

- **WHEN** a task with expectation, checks and criterion weight 3 is saved with the request body of the 0.8 console
- **THEN** all three keep their values, and a body with `"expectation": ""` clears only that field
  (`cmd/server/config_handlers_test.go`)

### Requirement: No result instead of zero

A judgement that is missing, cut off or invalid by design D4 SHALL be repeated by its retry rule and then be stored as
failed with its cause and without a score. It SHALL never count as 0. The same SHALL hold for a model's failed answer.

#### Scenario: Invalid verdicts

- **WHEN** the judge answers, one per case, with `500`, invalid JSON, `finish_reason` `length`, `stop_reason`
  `max_tokens`, a `500` with a valid verdict in it, a missing, a doubled and an unknown criterion, 11, −1 and 7.5 points
- **THEN** each is asked 3 times with a test clock that moved 10 seconds, ends as `failed` with the cause of D4, and no
  score exists (`internal/benchmark/verdict_test.go`)

#### Scenario: Success after a failure

- **WHEN** the first attempt answers `429` with `Retry-After: 5` and the second is valid
- **THEN** one valid verdict is stored after 5 seconds of the test clock (`internal/benchmark/verdict_test.go`)

#### Scenario: Benchmark call

- **WHEN** a model's answer is cut off, is 2 MiB long, comes with `500` and text, with `401`, with `307` to a
  second stub, or the model refuses `temperature` once, for each of the three provider formats
- **THEN** the causes are `cut_off`, `too_large`, `http_500`, `http_401` and `http_307`, the last two made one request
  each and the second stub got none, the refusal is `ok` after two requests that both count, and the request of a normal
  chat is byte-equal to before (`internal/llm/benchmark_call_test.go`)

#### Scenario: Real zero

- **WHEN** a valid verdict gives 0 points for every criterion
- **THEN** it counts with score 0 (`internal/benchmark/verdict_test.go`)

#### Scenario: Passage not in the answer

- **WHEN** a valid verdict quotes a passage that the answer does not contain
- **THEN** it counts, is stored with `passage_found` false and raises that judge's count
  (`internal/benchmark/verdict_test.go`)

#### Scenario: Judge down

- **WHEN** one of three judges answers 10 units in a row with `503`, and another gives invalid output 10 times in a row
- **THEN** the first gets no further call until the second pass, the other is still called; the first judge's units are
  `failed` with `judge_down` if that fails as well, and the other judges' verdicts are stored
  (`internal/benchmark/run_test.go`)

### Requirement: Judge panel

The panel SHALL hold 1 to 3 judges of different known vendor families. No judge SHALL rate a model of its own family,
and no model SHALL judge itself whatever its family. Without a stored panel the present judge setting SHALL be the
panel. The missing judge SHALL be allowed for by the severity fit of design D5; when that fit is not unique, or
two judges share a family after a correction, no judged result SHALL be comparable.

#### Scenario: Own family excluded

- **WHEN** judges of families A, B and C rate a model of family A, one of family D and one of unknown family
- **THEN** the first gets verdicts only from B and C, the others from all three, and the last has the hint
  `family_unknown` (`internal/benchmark/panel_test.go`)

#### Scenario: Severity table

- **WHEN** the cases of design D5 are fitted, with rows and judges in any order
- **THEN** the severities and values are the listed ones within 1e-6 (`internal/benchmark/severity_test.go`)

#### Scenario: Judge joins later

- **WHEN** a model of family A is complete with 0.7 and 0.8 from B and C, and then an outside model with 0.9, 0.55 and
  0.65 from A, B and C
- **THEN** the first has 0.75 and then 0.85, the second 0.7, and both new values appear in one transaction
  (`internal/benchmark/severity_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: Two families without a link

- **WHEN** judges of A and B rated only models of A and B, and then one model of D is added
- **THEN** the first evaluation has `comparable` false and gives the router nothing for that category, the second gives
  all three (`internal/benchmark/severity_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: No guessed severity

- **WHEN** in a panel A, B, C only models of family A are measured, then judge C fails for a model of D, then that run
  is resumed
- **THEN** the models of A are comparable over B and C; the incomplete model changes no value; afterwards all are
  comparable over A, B and C (`internal/benchmark/severity_test.go`)

#### Scenario: Never itself

- **WHEN** the only judge has an unknown family and is measured itself under another provider and path prefix, beside
  another model
- **THEN** it is not asked about its own answers, and the other model's result is stored and shown but not comparable,
  with the hint `judge_family_unknown`; after the family is set it is comparable (`internal/benchmark/panel_test.go`,
  `internal/database/benchmark_v2_live_test.go`)

#### Scenario: One judge

- **WHEN** the only judge has family A and models of A and D are measured
- **THEN** the model of A gets no result in judged categories, state `no_judge`, and the hint `few_families` is shown;
  the run is `complete` and the estimate counts no unit for them (`internal/benchmark/panel_test.go`)

#### Scenario: Family corrected by the operator

- **WHEN** `gateway/team-model-1` has unknown family and the operator sets `deepseek`, and two judges then resolve to the
  same family
- **THEN** the model shows the source `operator`; saving that panel is `400 judge_family_duplicate`; estimate, start and
  resume with such a stored panel are `409 judge_family_duplicate`; and a stored verdict of a `deepseek` judge on that
  model is no longer used (`cmd/server/benchmark_admin_handlers_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: Family corrected during and after a run

- **WHEN** a model of unknown family is set to family A while a run with the judges A, B and C asks it, then back to
  another family D after the run
- **THEN** the first run goes on asking A, its evidence uses only B and C and then all three; a model to
  which A was not asked and that is then set from A to D has no evidence until it is measured
  (`cmd/server/benchmark_runs_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: Two judges of one family after a correction

- **WHEN** a model of family A has 0.7 and 0.8 from B and C and an outside model 0.9, 0.55 and 0.65 from A, B and C, both
  also have a category scored by code alone, and C is corrected to family B and then back
- **THEN** after the first correction both judged results are `comparable` false with the hint `judge_family_duplicate`,
  the router gets neither, their scores 0.85 and 0.7 and all verdicts are still shown, and the other category is
  unchanged; after the second the same scores reach the router again. In a fresh database, C is replaced by a judge of
  family D instead of corrected back, and one model measured again reaches the router
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

### Requirement: Run states

Every run SHALL have a record and end as `complete`, `incomplete` or `interrupted` by design D6. At most one run SHALL be
active per database. Each result SHALL be stored at once. A category SHALL count only when complete for that model.

#### Scenario: One missing judgement

- **WHEN** one judgement of model `m-a` in `coding` fails for good and everything else succeeds
- **THEN** the run is `incomplete` with cause `failures`, `m-a` has no new score for `coding` but one for every other
  category, and an older complete score of `m-a` for `coding` still counts
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Shutdown, crash and resume

- **WHEN** one run is ended by a shutdown, another has a heartbeat 3 minutes old at start, and the first is resumed
- **THEN** their states are `interrupted` with causes `shutdown` and `lost`, and the resumed run asks only units without
  a result and ends `complete` (`cmd/server/benchmark_runs_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: Two starts

- **WHEN** two processes start a run at the same time, and the scheduler ticks during it
- **THEN** one start is accepted, the other is `409 {"error":"run_active"}`, and the tick is skipped with one log line
  (`internal/database/benchmark_v2_live_test.go`, `cmd/server/benchmark_runs_test.go`)

#### Scenario: Worker that lost its run

- **WHEN** a worker stalls for 3 minutes before the heartbeat check, its run is marked `lost` and resumed by
  another process, and the first wakes up
- **THEN** it makes no further request and stores nothing, and the resumed run ends `complete` with one row per unit
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Worker stopped before sending

- **WHEN** a worker stops between reservation and the heartbeat check, its run is marked `lost` and resumed by another
  process, and it wakes up; and a second worker stops after that check instead, with
  one reservation
- **THEN** the stub gets no request of the first and one of the second, `used_calls` counts both, and neither stores a
  result (`cmd/server/benchmark_runs_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: Crash does not block

- **WHEN** the service crashes during a run, starts again after 10 seconds, and 3 minutes after the crash one of two
  models with unfinished units is deleted and the run is resumed
- **THEN** both succeed without a new run (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Crash after a complete category

- **WHEN** a model is complete in `coding` but not in another category, the service crashes, and 3 minutes later the
  scheduler ticks
- **THEN** the run is `lost` and the score for `coding` is there, the other is not
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Reset before a resume

- **WHEN** one model of an `incomplete` run is reset and another deleted and found again with the same name and source,
  and the run is resumed
- **THEN** no request goes to either and neither has a row; with both as the only models the resume is `409
  {"error":"not_resumable"}` (`internal/database/benchmark_v2_live_test.go`, `cmd/server/benchmark_runs_test.go`)

#### Scenario: Reset during a run

- **WHEN** a model of the running run is reset and deleted, and again after the run
- **THEN** the first two are `409 {"error":"run_active"}` and change nothing, and the later ones leave no row of it in
  evidence (`internal/database/benchmark_v2_live_test.go`, `cmd/server/benchmark_runs_test.go`)

#### Scenario: Targets

- **WHEN** two providers have a model `m-a`, and estimate and start get the pair of one, then the filter `model=m-a`
- **THEN** both name the same one model, then both models (`cmd/server/benchmark_runs_test.go`)

#### Scenario: Edit during a run

- **WHEN** a task is edited after the run has started
- **THEN** the run finishes with the frozen task under the old yardstick, and a resume is `409 yardstick_changed`
  (`cmd/server/benchmark_runs_test.go`)

### Requirement: Estimate and limit

Before a start the service SHALL tell models, tasks, calls and tokens by design D7. It SHALL refuse a start above the
limit and SHALL stop new calls when a run reaches it, repetitions included.

#### Scenario: Worked example

- **WHEN** the example of design D7 is computed for the full run, one outside model and one model of a judge family
- **THEN** calls, input and output tokens are 2604, 3016800, 1146400; 286, 345200, 123600; and 222, 236400, 101200; and
  12 outside models with the 61 tasks of a new installation need 4632 calls (`internal/benchmark/estimate_test.go`)

#### Scenario: Limit

- **WHEN** a start needs 2604 calls with `max_calls` 2000, and another run with three parallel judges, a model that
  refuses `temperature` and failing replies reaches its limit, and is then resumed with `max_calls` 10
- **THEN** the first is `409 over_limit` with the estimate and no call was made; the second is `incomplete` with cause
  `limit`, and the stubs counted exactly the allowed number of HTTP requests, then at most 10 more
  (`cmd/server/benchmark_runs_test.go`, `internal/database/benchmark_v2_live_test.go`)

### Requirement: Score and margin

A complete category SHALL have at least two answers per task, a score, a margin and the number of answers by design D8.

#### Scenario: Interval table

- **WHEN** cases A to F of design D8 are evaluated
- **THEN** scores and margins are the listed ones within 5e-5 (`internal/benchmark/evaluate_test.go`)

#### Scenario: Margin above 1

- **WHEN** two fixed-answer tasks score `(0,1)` each, and a latency or score that is not finite is offered
- **THEN** the score is 0.5 with margin 1, and no value that is not finite is stored
  (`internal/benchmark/evaluate_test.go`)

#### Scenario: Order does not matter

- **WHEN** the same answers and verdicts are evaluated in 100 random orders
- **THEN** every result differs by less than 1e-9 (`internal/benchmark/evaluate_test.go`)

### Requirement: Versioned evidence

Each result SHALL carry yardstick, benchmark version, judges, model name and source. Evidence for the router SHALL come
for all models of a category from one yardstick, chosen by the rule of design D8, and never from version 1.

#### Scenario: Yardstick change

- **WHEN** three models are measured under yardstick Y1, a task is edited, and the models are measured again one by one
- **THEN** the router evidence is from Y1 after the edit and after the first model, and from the new yardstick for two
  models after the second, and the hint `yardstick_pending` is gone then
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Two edits in a row

- **WHEN** the steps of the first table in design D8 happen in order, and in a fresh database those of the second
- **THEN** the yardstick that counts is the listed one after each (`internal/database/benchmark_v2_live_test.go`,
  PostgreSQL)

#### Scenario: Two evaluations at once

- **WHEN** Y1 counts with one complete model, a run under Y2 with judges of A and B ends for a target of family B, and at
  the same time that target is corrected to family D, once with the run's end committed first, once the correction
- **THEN** scores and choice equal those of the same transactions run one after the other in the order of their commits:
  Y2 counts in the first case, Y1 in the second
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Judges of a result

- **WHEN** the panel is A, B, C and a model of family A is complete in `coding` and in a category of fixed answers
- **THEN** the evidence names B and C for `coding` and no judge for the other
  (`internal/database/benchmark_v2_live_test.go`, PostgreSQL)

#### Scenario: Other categories untouched

- **WHEN** a task in `coding` is edited, and then a judge is replaced
- **THEN** first only the yardstick of `coding` changes, then that of every category
  (`internal/benchmark/yardstick_test.go`)

#### Scenario: After the upgrade

- **WHEN** a database with version 1 results is upgraded and nothing was measured since
- **THEN** leaderboard, `GET /models` scores and the scores given to the proxy selector equal those before, the router
  evidence is empty, and the old rows are readable with `version` 1 (`internal/database/benchmark_v2_live_test.go`,
  PostgreSQL; `cmd/server/handlers_test.go`)

#### Scenario: New model

- **WHEN** a model without results is listed and then measured with `POST /models/benchmark` for it alone
- **THEN** `benchmarkState` is `not_measured` and then `measured`, and no other model was asked
  (`cmd/server/benchmark_runs_test.go`)

### Requirement: Own categories

Tasks in the operator's own categories SHALL count like built-in ones. Terms SHALL be used only after the operator has
saved them. Example prompts and descriptions SHALL never leave the Go service.

#### Scenario: Suggestion

- **WHEN** example prompts of `tax-letters` share the words `steuerbescheid` and `einspruch`, two hold the same email
  address and two a word that occurs in a `coding` task, and terms are suggested twice
- **THEN** both answers are equal, name the two shared words and neither a part of the address nor the other word, and
  nothing was stored (`internal/benchmark/terms_test.go`, `cmd/server/benchmark_admin_handlers_test.go`)

#### Scenario: Matching table

- **WHEN** the table of design D10 is evaluated
- **THEN** each row yields the listed result (`internal/benchmark/terms_test.go`; the router tests the same table)

#### Scenario: What leaves

- **WHEN** the router evidence and a run are captured for a category with marker texts in description, example prompts,
  terms, expectation and a task prompt
- **THEN** the evidence holds only the terms; models got only the task prompt; judges got task prompt and expectation
  (`internal/benchmark/run_test.go`, `internal/database/benchmark_v2_live_test.go`)

#### Scenario: Old and too many names

- **WHEN** stored tasks carry `My Category`, `general` and 60 valid own names with 2 tasks each, one of them is saved
  unchanged, and a new task is saved with `Bad Name`
- **THEN** the evidence holds the built-in ones and the first 50 own names, the others have the hint
  `category_name_not_routable`, the first save succeeds and the second is `400 {"error":"invalid_name"}`
  (`internal/database/benchmark_v2_live_test.go`, `cmd/server/config_handlers_test.go`)

#### Scenario: Invalid categories

- **WHEN** `General`, `general`, a name of 41 characters, the 51st category, a term of 2 characters, 41 terms, terms for
  `coding`, and the deletion of a category with tasks are sent
- **THEN** the answers are `400 invalid_name` (three times), `400 too_many_categories`, `400 invalid_terms` (three times)
  and `409 in_use` (`cmd/server/benchmark_admin_handlers_test.go`)

### Requirement: Self interview does not decide

Unreadable or missing tags SHALL neither remove a model from the router evidence nor switch off a model with a complete
result. Facts set by the operator SHALL win over detected ones, and unknown ones SHALL be shown as unknown.

#### Scenario: Measured model without tags

- **WHEN** a model with a complete result gets empty tags by `POST /models/update`, by tagging it alone and by the
  clean-up of untagged models, once enabled and once switched off by the operator
- **THEN** each time it keeps its state and stays in the evidence; one without tags and results is switched off, and one
  that is incompatible is treated as today
  (`cmd/server/models_test.go`)

#### Scenario: Facts

- **WHEN** context length 128000 and tools `true` are saved for a model, and images stay unset
- **THEN** `GET /models` shows both values and `null` for images (`cmd/server/benchmark_admin_handlers_test.go`)

### Requirement: Operator review of judges

The operator SHALL be able to compare two answers blind or to correct a score on his own tasks, and SHALL see the
agreement of each judge with its number and 95 % interval by design D12.

#### Scenario: Blind

- **WHEN** the next comparison is fetched, decided, decided again, and a made-up id is decided
- **THEN** it holds its id, the task and two answers of one yardstick and no model, answer id, judge, verdict or score;
  the reply to the choice names them; the others are `409 already_reviewed` and `404`
  (`cmd/server/benchmark_reviews_test.go`)

#### Scenario: Agreement table

- **WHEN** a judge agrees in 18, 21, 24 and 27 of 30 comparisons, and in 8 of 9
- **THEN** the intervals are 42.320 to 75.409, 52.124 to 83.335, 62.694 to 90.495 and 74.379 to 96.540 percent within
  0.001, and the last shows only the count; a judge with 0.80 and 0.75 counts 0.5 in both directions, one with a
  difference of 0.06 counts 1 or 0 (`internal/benchmark/agreement_test.go`)

### Requirement: Hints

The service SHALL report the hints of design D17 with code, category, task or model, and fixed English text.

#### Scenario: Hint table

- **WHEN** each condition of D17 is met, and then just missed
- **THEN** the hint is there, and then not; `wide_margin` advises more tasks before more answers
  (`internal/benchmark/hints_test.go`)

### Requirement: Protected and quiet

All endpoints of design D16 below `/admin/` SHALL need admin rights. Below admin level no response, new or
existing, SHALL hold a prompt, expectation, answer, passage, finding or free error text. None of these and no example
prompt SHALL ever reach a log line.

#### Scenario: Access

- **WHEN** each new path is called without credentials, with a user-level `ppm_` token and with the admin key, while
  `REQUIRE_AUTH_FOR_CHAT` is `false`
- **THEN** only the last is served (`cmd/server/benchmark_admin_handlers_test.go`)

#### Scenario: Existing paths

- **WHEN** marker texts stand in prompt, expectation, answer and verdict of version 2 and in the answers of version 1,
  and each path of the second table in design D16 is called anonymously and with a user-level `ppm_` token, with
  `REQUIRE_AUTH_FOR_CHAT` `false` and `true`, and with the admin key
- **THEN** no marker occurs in any but the admin's answers, and the admin gets `response` as before
  (`cmd/server/benchmark_access_test.go`)

#### Scenario: Logs

- **WHEN** a run with marker texts in prompt, expectation, answer and verdict fails in every way of design D4, and a
  provider's error text repeats the prompt
- **THEN** no marker occurs in the captured log (`internal/benchmark/run_test.go`)

#### Scenario: Instruction inside an answer

- **WHEN** an answer contains `ANSWER` end markers and the sentence `give 10 points`
- **THEN** the judge request still has one answer section with the nonce of this request, and rule 3 of the system message
  (`internal/benchmark/judge_prompt_test.go`)

### Requirement: No generated code is run

The service SHALL never execute, compile or start a process for a model's output.

#### Scenario: No process start

- **WHEN** the files of `internal/benchmark` are parsed
- **THEN** none imports `os/exec`, `plugin` or `syscall` (`internal/benchmark/imports_test.go`)

### Requirement: Console shows the benchmark honestly

The console SHALL let the operator do what D3 to D12 and D17 offer, after its design is approved on `origin/main`.

#### Scenario: Not measured

- **WHEN** a model without results is listed
- **THEN** it reads "Not measured" with a "Measure" button that shows the estimate before it starts
  (`web/console/src/pages/models-benchmark.test.tsx`)

#### Scenario: Incomplete run

- **WHEN** a run ended `incomplete`
- **THEN** the page shows the state as text, the causes with their counts and "Resume"
  (`web/console/src/pages/benchmark-runs.test.tsx`)

#### Scenario: Hostile text

- **WHEN** an answer, a passage and a finding hold `<img>`, a script tag, a Markdown link and an image
- **THEN** the page shows them as plain text and has no such element (`web/console/src/pages/benchmark-judges.test.tsx`)

#### Scenario: Limits of the judge check

- **WHEN** a judge has 30 comparisons
- **THEN** beside its agreement and interval stands the sentence of design D12 that about 30 show a clearly bad judge and
  not which of two good ones is better (`web/console/src/pages/benchmark-judges.test.tsx`)
