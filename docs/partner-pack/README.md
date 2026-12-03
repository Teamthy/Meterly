# Partner and reviewer pack

Documents to send to **reviewers/mentors** and to **partners** (meter makers, MAPs, DisCos, estates, government bodies).

| File | Send to | Purpose |
|---|---|---|
| `01_PROJECT_OVERVIEW.md` | Mentor, reviewer, advisor | Full picture: problem, product, how it works, status, technical and non-technical, business, risks, plan |
| `07_REVIEWER_COVER_NOTE.md` | Mentor, reviewer | Email to send with the overview, plus 20 review questions |
| `02_PARTNER_ONE_PAGER.md` | Partners | One-page pitch |
| `03_INTEGRATION_SPEC.md` | Partner engineers | The remote-credit contract **v1.1** (matches `internal/providers/heshttp`) |
| `04_PILOT_PROPOSAL.md` | Partners | 60-day pilot, scope, measures, safety |
| `05_PARTNER_QUESTIONNAIRE.md` | Partners | What we need to learn |
| `06_OUTREACH_PLAYBOOK.md` | Founder (internal) | Who to approach, templates, tracker |

Before sending: fill every `[PLACEHOLDER]`, check names and facts marked as "to verify", and have counsel review anything contractual. Keep the spec in step with `internal/providers/heshttp/heshttp.go`. If the contract changes, update `03_INTEGRATION_SPEC.md` in the same PR.

The partner-facing simulator and conformance script mentioned in the spec are **planned, not built** (see `docs/prompts/MASTER_PROMPT_BATCHES.md`).
