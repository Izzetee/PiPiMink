# Product roadmap

One entry per section, with its current state. No dates; planned work lives in OpenSpec changes.

## Sections

Order follows the sidebar (Models, Providers, Config, Settings, Analytics, Users), then setup.

1. **model-dashboard** (`/console/models`): implemented. Model table with stat filters, search, sorting, bulk tag and
   benchmark, detail panel with benchmark results, enable, reasoning flag, reset and delete, progress of running
   operations.
2. **provider-management** (`/console/providers`): implemented. Provider list and detail, add, edit, duplicate, delete,
   enable, connectivity test and per-model configurations.
3. **config-and-benchmarks** (`/console/config`): implemented. Benchmark tasks (create, edit, delete, enable), score
   matrix, benchmark runs, editable tagging prompts with a test preview.
4. **settings** (`/console/settings`): implemented. Runtime settings in category tabs with a global save bar, plus the
   API key vault.
5. **analytics** (`/console/analytics`): implemented. KPI cards, model usage charts, latency views, paged routing
   decision log with detail, time range selection.
6. **auth** (`/console/users`): implemented. Auth provider (OAuth), users, groups with routing rules, audit log. LDAP is
   shown as "Coming Soon" only.
7. **setup** (shown instead of the console on a fresh instance, and the login screen): implemented. Three-step wizard
   and login with OAuth or the admin API key.

## Known gaps

- Web fonts load from a third-party CDN (self-hosting is backlog).
- The console has a light and a dark theme but no screenshots or Penpot library yet (follow-up change
  `penpot-enable`).
- There is no read-only banner for an instance whose configuration files are read-only.
- Remaining accessibility gaps: the shell keyboard, status messages, focus hidden by the fixed bottom bars and reduced
  motion (`ui-a11y-shell`); section dialogs, tab roles, sort headers, names for icon-only buttons, labels for search
  fields, target size, reflow, permission states and auth errors that are only logged (`ui-a11y-sections`).
