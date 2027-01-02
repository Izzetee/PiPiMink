# Evaluation sets

Synthetic prompts with their expected category, used to measure how the router detects categories (design D18 of the
change `router-decision-api`). All prompts are written for this purpose. None is a real user prompt or copied text, and
none holds a name of a person, company, product of a company or host, an address or anything that looks like a secret.

## The three files

| File | Purpose | Size |
| --- | --- | --- |
| `train.jsonl` | training the local models | 60 per label and language |
| `tune.jsonl` | changing keywords, settings and thresholds, as often as needed | 10 per label and language |
| `prompts.jsonl` | final test: one measurement of all variants at the end of M0 | 20 per label and language |

## Who may read which

| File | May read | Must not read |
| --- | --- | --- |
| `prompts.jsonl` | the authors and reviewers of the final test; `router-eval` only with `--final` | whoever writes tuning or training prompts, keywords or the model |
| `tune.jsonl` | whoever changes keywords, settings, thresholds or the model | the author of `train.jsonl` |
| `train.jsonl` | whoever writes or trains the model | no restriction beyond the above |

The three files are written by different tasks. The test `router/core/tests/evalset.rs` reads them mechanically; anyone
may run it, because its failures name file, line and id and never a text. Do not quote a prompt of `prompts.jsonl` in a
commit, pull request, comment, artifact or summary: use ids and counts.

## Line format

One object per line, these four keys in this order, no spaces between them:

`{"id":"<lang>-<label>-<nn>","lang":"<lang>","category":"<label>","text":"<prompt>"}`

`lang` is `de` or `en`, `nn` counts from `01`. A text has at most 600 characters. Two texts that differ only in case,
umlaut spelling, punctuation or spacing count as equal, and no text appears twice, neither in one file nor in two.

## Label guide

The label is what an expert would mainly grade in the answer.

| Label | The answer is mainly graded on |
| --- | --- |
| `coding` | writing, changing, explaining or debugging software, queries or scripts, without a security aim |
| `coding-security` | finding, explaining, preventing or fixing a weakness of software |
| `reasoning` | a result that has to be derived in several steps: calculation, logic, planning under conditions |
| `summarization` | reducing a given content to its essentials |
| `instruction-following` | keeping explicit rules of form, number or length, while the content itself is easy |
| `creative-writing` | inventing a literary or promotional text |
| `factual-qa` | a known fact or definition, without derivation |
| `general` | none of the above, for example small talk, everyday advice, a simple message or a translation |

- Every prompt has one clearly best label. A prompt that could be defended under two labels is discarded.
- The form of a text must not give away its label. In every file, per language and over the whole file, the best single
  length threshold in either direction, and the presence or absence of quotation marks or of line breaks, each reach at
  most F1 0.60 for any label. Layout in general gives no label away either.
- A format or length rule alone does not make a prompt `instruction-following`: when the content needs work, the label
  is that of the content.
- A prompt may use words of another category as long as its label stays clear.
- At least a quarter of the tuning and final test prompts hold no keyword of design D5.
- At least 16 of the final test prompts hold a keyword of design D5 of a category other than their label.
