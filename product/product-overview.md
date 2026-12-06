# Product overview

## What PiPiMink is

PiPiMink is a Go service that routes each prompt to the large language model most likely to give the best answer for
that request. Output quality is the goal, not token cost. It exposes OpenAI-compatible and Ollama-compatible APIs, so
existing clients keep working, and it can talk to any OpenAI-compatible provider and to Anthropic Claude.

Two LLM calls make up a routed request. During a model refresh every model describes its own strengths and weaknesses
as capability tags. Per request, a configurable meta-model reads the prompt, the tags and the benchmark scores of all
enabled models and picks one; the prompt is then forwarded to that model.

## The console

The console is the web UI served at `/console/`. It is where an operator prepares and watches this routing: which models
exist, how they are tagged and scored, which providers feed them, and how requests are routed in practice.

### Who uses it

- **Administrator**: runs the instance, owns providers, benchmarks, settings and users. Signs in with the admin API key
  or through OAuth.
- **User** (OAuth sign-in only): sees the navigation and the user menu, but every page shows "Admin access required"
  (with a field for the admin API key when the instance has one), because every console page uses admin-only APIs.

### Problems it solves

- Finding out which models a set of providers offers and keeping that list current.
- Judging models by benchmarks the operator defines instead of generic public leaderboards.
- Controlling which models take part in routing (enable, disable, reset, delete).
- Connecting providers, including several endpoints or deployments under one provider, without editing files.
- Seeing how routing behaves: volume, latency, which model was chosen and why.
- Managing who may use the instance and which providers or models a group may reach.
- Getting a fresh instance to a first routed request without reading documentation.

## Main flows

1. **First run**: the setup wizard asks for an admin API key, adds a first provider and discovers models, then opens the
   console (section `setup`).
2. **Build the model registry**: discover models, tag them, optionally benchmark them, enable the good ones
   (sections `model-dashboard`, `config-and-benchmarks`).
3. **Maintain providers**: add, edit, test and disable providers and per-model endpoint overrides
   (section `provider-management`).
4. **Tune the instance**: change runtime settings and store provider API keys in the vault (section `settings`).
5. **Observe**: read request volume, latency and individual routing decisions (section `analytics`).
6. **Govern access**: configure the OAuth provider, manage users and groups, review the audit log (section `auth`).

## Source of truth

These files describe the console as it is in `web/console/src/`. The code wins on conflict. A console change cites and
updates the section file it refines (`openspec/project.md`).
