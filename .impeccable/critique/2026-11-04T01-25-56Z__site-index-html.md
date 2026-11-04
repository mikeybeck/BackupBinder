---
target: site/index.html
total_score: 19
max_score: 32
na_heuristics: 7,10
p0_count: 1
p1_count: 2
target_identity: "file:/home/mikey/code/local-backup/site/index.html"
target_fingerprint: "sha256:e18f82dbe5e295d074209173473b4e8b1efb28c4a8ebe38b7be220482dee3ec2"
target_path: /home/mikey/code/local-backup/site/index.html
timestamp: 2026-11-04T01-25-56Z
slug: site-index-html
---
Method: dual-agent (A: 0445b821-a91d-4608-99f1-5af125f37d3b · B: 3073facd-4636-4393-84f0-a37eef495305)

## Design Health Score

| # | Heuristic | Score | Key Issue |
|---|-----------|-------|-----------|
| 1 | Visibility of System Status | 2 | Scroll-spy maps `#what`/`#how` to brand tab; mid-drawer location is invisible |
| 2 | Match System / Real World | 3 | Cabinet metaphor lands; `Backup` label on `setup`, MCP jargon early |
| 3 | User Control and Freedom | 3 | Skip/nav/peek/stamps work; no chrome re-entry to What/How |
| 4 | Consistency and Standards | 2 | Same stamp verb → `#start` vs install walk; Docs ≠ handbook voice |
| 5 | Error Prevention | 2 | Long CLI lines need horizontal scroll; placeholders invite bad copy-paste |
| 6 | Recognition Rather Than Recall | 2 | Must recall Match→inventory; What/How absent from tabs |
| 7 | Flexibility and Efficiency | n/a | Persuade surface |
| 8 | Aesthetic and Minimalist Design | 3 | World is purposeful; doors still flirt with card-grid sameness |
| 9 | Error Recovery | 2 | Mentions JSON failures; never shows a failed check or recovery beat |
| 10 | Help and Documentation | n/a | Persuade surface |
| **Total** | | **19/32** | **Acceptable (~59%)** |

## Design Specificity Verdict

**LLM assessment:** Authored for BackupBinder, not category-swappable. Hero proof sheet and First-win command sheet are product-shaped. Residual risk: `#how` door flaps still read as an equal feature triad; repeating cream sheet + hollow stamp (Match / Checked) can feel like a motif kit.

**Deterministic scan:** `impeccable detect` exit 0, **5 advisory** `design-system-radius` on `site/index.html` (5px, 10px, 4px, 7px, 6px). First four match `site/DESIGN.md` marketing radii — false positives vs root DESIGN.md. **6px** on door faces is less documented — possible real drift (`border-radius: 0 6px 4px 4px`).

**Visual overlays:** No reliable user-visible overlay (no browser mutation/injection in session).

## Overall Impression

Prior P1s (blank hero, isomorphic folders, trust overload) largely land. Score dipped because conversion and chrome consistency are now the weak joints: clipped/scrollable first-win commands, twin stamp destinations, and mid-drawer IA that lies via the brand tab. Biggest opportunity: make the First-win sheet fully copyable and give the two stamps different verbs or roles.

## What's Working

1. Hero proof sheet sells restore confidence without fake testimonials.
2. Folder differentiation (flow / doors / trust sheet / command sheet) breaks identical-slab rhythm.
3. Material discipline — metal, hard borders, stamp teal for action; brand-scale h1 still wins.

## Priority Issues

1. **[P0] First-win commands hard to use** — Long `white-space: pre` lines force horizontal scroll; first win becomes awkward to copy. **Fix:** Wrap/stack tokens so full commands stay readable. **Suggested:** `/impeccable adapt site/index.html`

2. **[P1] Dual “Prove a restore” destinations** — Hero → `#start`; start → install walk. Same verb, two outcomes. **Fix:** Differentiate verbs or demote the second stamp. **Suggested:** `/impeccable clarify site/index.html`

3. **[P1] Mid-drawer IA invisible / status lies** — What/How only via peek/scroll; spy maps them to brand. **Fix:** Tabs for What/How, or stop claiming place via brand `aria-current`. **Suggested:** `/impeccable layout site/index.html`

4. **[P2] “Backup” step labels `setup`** — Preventable CLI mismatch. **Fix:** Rename to Setup. **Suggested:** `/impeccable clarify site/index.html`

5. **[P2] Example proof under-marked** — Muted “Example inventory” can read as a live pass. **Fix:** Stronger EXAMPLE chrome. **Suggested:** `/impeccable harden site/index.html`

## Persona Red Flags

**First-timer:** Scrollable commands; Backup≠setup; Agent/MCP before a binary; Docs≠handbook label.

**Power / agent-adjacent:** Agent is a paragraph + deep link; no on-page MCP invoke shape.

**Privacy / local-first:** Captions help, but hero lede still leads with “Copy it elsewhere if you want.”

## Minor Observations

- Sticky chrome may clip `#trust` / `#start` without `scroll-margin-top`.
- Mobile tab rail can hide First win.
- Door visible labels are spans; h3s visually-hidden — outline mismatch.
- Match (teal) vs Checked (ok) — two stamp dialects.
- Door face 6px radius undocumented in site/DESIGN.md rounded scale.

## Questions to Consider

1. If First-win already shows the commands, why does the climax stamp leave for the handbook?
2. Should `#how` earn a tab, or is it expendable before Trust?
3. Would one failed inventory row persuade harder than another perfect Match?
4. Is “Docs” honest, or should the tab say “Handbook”?
