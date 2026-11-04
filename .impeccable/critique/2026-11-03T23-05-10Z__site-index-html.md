---
target: site/index.html
total_score: 21
max_score: 32
na_heuristics: 7,10
p0_count: 0
p1_count: 3
target_identity: "file:/home/mikey/code/local-backup/site/index.html"
target_fingerprint: "sha256:66171d94472fe6bea4999e5eb4bf1dfb84e0f593b73fd421d49daf17d4b5a9bd"
target_path: /home/mikey/code/local-backup/site/index.html
timestamp: 2026-11-03T23-05-10Z
slug: site-index-html
closed: true
---
Method: dual-agent (A: a62119a9-c2d3-4dee-986c-2b8853f93d64 · B: fc476c96-5c14-4a26-bdbf-411b8bed8e50)

## Design Health Score

| # | Heuristic | Score | Key Issue |
|---|-----------|-------|-----------|
| 1 | Visibility of System Status | 2 | Scroll-spy clears `aria-current` mid-drawer; middle sections have no lit tab |
| 2 | Match System / Real World | 3 | Cabinet metaphor lands; `serve` / JSON / MCP / addon leak early for non-operators |
| 3 | User Control and Freedom | 3 | Skip + tabs + peek exit freely; mobile tab rail can hide Trust / Get started |
| 4 | Consistency and Standards | 3 | Shell matches docs; twin `.stamp` CTAs + Docs vs `#start` blur the primary path |
| 5 | Error Prevention | 3 | Strong mental-model guards (empty scratch, secrets, remotes optional)—persuasive, not interactive |
| 6 | Recognition Rather Than Recall | 2 | First win lives off-page; no on-page command sheet or product preview |
| 7 | Flexibility and Efficiency | n/a | Persuade landing—no expert accelerators expected |
| 8 | Aesthetic and Minimalist Design | 2 | Shell is disciplined; four isomorphic manila folders flatten hierarchy after the hero |
| 9 | Error Recovery | 2 | Trust names refusals; page never shows a failed run or recovery next step |
| 10 | Help and Documentation | n/a | Persuade surface; handbook under Docs |
| **Total** | | **21/32** | **Acceptable (~66%)** |

## Design Specificity Verdict

**LLM assessment:** Authored for BackupBinder at the chrome layer; category-swappable in the content layer. Graphite drawer, hanging manila tabs, kraft spines, skewed teal stamp, and brand-first hero are a real Filing Cabinet Tab Index world. Inside each `.folder--section`, the page repeats spine + kraft tab + h2 + lede + ruled list—swap the copy and those folders could sell any local CLI. Specificity is material, not evidentiary: the first viewport shows empty manila, not the archive or restore proof.

**Deterministic scan:** `impeccable detect` on `site/index.html` — exit 0, **4 advisory** findings, all `design-system-radius` (5px / 10px / 4px / 7px). `site/docs/index.html` — 3 more of the same family. **False positives relative to `site/DESIGN.md`**, which documents `rounded.tab` (5px), `folder` (0 10px 4px 4px), `folder-tab` (4px), `peek` (7px). Detector likely compares against root `DESIGN.md` (localhost binder radii 6/8/3), so this is design-system dual-surface drift, not accidental soft UI.

**Visual overlays:** No reliable user-visible overlay. Assessment B had no browser mutation/injection APIs; live-server briefly on port 8401 then stopped; `[Human]` overlay not shown.

## Overall Impression

The cabinet shell is genuine craft and passes the brand test. The page then teaches with four same-weight manila slabs and points off-site for the first win—so Persuade cools into a policy appendix. Biggest opportunity: put one real archive/restore artifact on the hero face, then make each folder do a different job so Trust and Get started feel like climax and close, not more bullets.

## What's Working

1. **Cabinet system is real craft** — metal chrome, hanging tabs, kraft spine, stamp press, Archivo vs Source Sans; docs reuse the same drawer.
2. **Brand-first hero** — `h1.brand` dominates; one stamp; peek tips the next folder.
3. **Honest Persuade copy** — local archive, optional remotes, empty-scratch restore, WordPress-as-addon; no fake logos or cloud theater.

## Priority Issues

1. **[P1] Hero is blank manila, not the product**
   - **Why:** Backup trust is visual; visitors must imagine restore confidence.
   - **Fix:** One dominant artifact on `#top` (last-run UI, scratch inventory match, or labeled site folder)—not icon rows.
   - **Suggested command:** `/impeccable overdrive site/index.html`

2. **[P1] Post-hero folders are isomorphic**
   - **Why:** `#what`–`#start` share the same DNA; scroll is one repeated component; emotional valley.
   - **Fix:** Differentiate by job (flow steps / three flaps / stamped trust sheet / cream start sheet).
   - **Suggested command:** `/impeccable layout site/index.html`

3. **[P1] Trust overloads and restates**
   - **Why:** Captions + five bullets re-say hero promises; high-stakes moment becomes a checklist.
   - **Fix:** Three non-negotiables on the face; move WordPress/id+root detail to Docs or a disclosure.
   - **Suggested command:** `/impeccable distill site/index.html`

4. **[P2] Primary path is multiply labeled**
   - **Why:** Docs tab, Get started tab, two stamps, and `#start` aside all converge on the handbook.
   - **Fix:** One stamp verb; Docs = handbook; demote duplicate stamp/aside echo.
   - **Suggested command:** `/impeccable clarify site/index.html`

5. **[P2] Get started end has no recognizable first win**
   - **Why:** `site/DESIGN.md` defines cream `.sheet`; `#start` omits it—peak-end stays cold.
   - **Fix:** On-page mini sheet: `doctor` → backup → `test_restore` with the stamp as exit.
   - **Suggested command:** `/impeccable onboard site/index.html`

## Persona Red Flags

**First-timer backup operator:** `#how` drops `serve`, JSON, and stdio MCP before a first backup; twin Get started vs Docs feels like a quiz; empty hero / thin `#start` give no picture of success.

**Power user / agent-adjacent:** Binary name `backupbinder` absent on the landing; agent door has no MCP/config teaser or agents handbook link; GitHub only in the footer.

**Privacy-conscious local-first person:** Destinations (S3, B2, Google Drive) appear before Trust’s “optional copies”; secrets-off-contract punch is buried in trust bullet 2.

## Minor Observations

- `.folder__tab-label` is `aria-hidden` while duplicating titles.
- Brand tab kraft inset when not current is easy to miss for “where am I.”
- Motion is only hero-settle + hover—under the drawer metaphor’s potential.
- Root `DESIGN.md` vs `site/DESIGN.md` radius scales disagree; detector noise will continue until documented or ignored.
- CONTEXT note only: marketing radii are intentional per `site/DESIGN.md`; treat CLI advisories as dual-surface token drift.

## Questions to Consider

1. If the hero folder showed a real scratch restore that matched, would you still need four teaching folders before the stamp?
2. Should “Get started” mean *prove restore*, with Docs as the only handbook entry?
3. Is the cabinet selling *trustworthy local archive*, or accidentally *three interfaces*?
4. What single artifact would make a privacy-first visitor say “this never leaves my machine” without a bullet?
