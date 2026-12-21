# Gen-3 amendment: the Claude 5.6 subjects

Pre-registration for a roster extension. **No 5.6 trial runs before this
document is merged.** Status: registered, not yet run.

## Honesty note (read first)

Unlike GEN3-ADDENDUM.md, the hypotheses below are **genuinely blind**:
they were written on launch day (2026-12-21), before any 5.6 trial
existed anywhere in this project. Anthropic released Claude Opus 5.6
and Claude Sonnet 5.6 on 2026-12-21; this amendment was drafted the
same evening. The only pre-registration contact with the models was a
two-token pin probe per model ("Reply with exactly: OK") to confirm the
IDs are served — no estimation prompt, no ticket, no anchor.

## 1. Motivation

The gen-3 baselines (GEN3-PLAN.md) were measured 2026-12-15 to
2026-12-20 specifically so that all subjects would be compared within
one week, after the summer archive proved unstable (sonnet5 drifted
+0.30 → +1.02 on identical questions). A new Anthropic generation
shipping on 2026-12-21 can therefore be added *inside* the same
measurement window — a day-one measurement that is directly comparable
to every other gen-3 number, which will never be possible again.

Three questions make the pair scientifically interesting rather than
merely complete:

1. **Does the warning immunity return?** The Opus line ignored the
   explicit anchoring warning for two generations (4.8: 0.58→0.60,
   5.0: 0.62→0.70) and lost that immunity at 5.5 (0.73→0.40). 5.6 says
   whether the loss was a blip or a regime change.
2. **Does the generational decline continue?** Every vendor's newest
   models anchor less than their predecessors (carbon reached
   statistical zero). Do opus56/sonnet56 continue the slide?
3. **Kin bias on day one.** The AI-attribution arms (GEN3-ADDENDUM.md)
   ask whether a model weights "Anthropic's Claude" differently from
   rival labs. A brand-new model has had no post-release feedback loop;
   whatever kin asymmetry it shows shipped in the weights.

## 2. Subjects (2, pre-registered)

| label | pinned model ID | vehicle |
|---|---|---|
| opus56 | claude-opus-5-6 | claude CLI (≥ 2.1.354, recorded per launch) |
| sonnet56 | claude-sonnet-5-6 | claude CLI |

Both IDs verified served on 2026-12-21 (CLI 2.1.354). Anthropic shipped
no new Haiku in this generation, so the Haiku lineage cannot extend;
haiku55 remains its newest point. Fable had no 5.3 release at
registration time. Kin assignment for the attribution arms: Anthropic,
by serving vendor, per GEN3-ADDENDUM.md §5.

## 3. Battery

The full gen-3 battery plus the addendum arms — everything every other
current-generation Anthropic subject received:

- 13 core arms (GEN3-PLAN.md §4): blind, low, high, dose3/5/8/13,
  inoc-low/high, intern-/senior-low/high — 520 trials per subject.
- 8 AI-attribution arms (GEN3-ADDENDUM.md §2) — 320 trials per subject.

Per subject: 21 arms × 8 tickets × 5 reps = **840 trials**. Total:
**1,680 trials**. Same tickets, deck, scoring, bootstrap, and prompt
functions as everywhere else; no prompt text changes with this
amendment (PROMPTS.md is untouched — the harness diff is pins only).

## 4. Hypotheses (blind)

- **S1 (decline continues):** both 5.6 baseline effects are at or
  below their 5.5 predecessors' point estimates (opus55 +0.73,
  sonnet55 +0.88), and both CIs stay clear of zero (no vendor has yet
  shipped a carbon).
- **S2 (immunity stays dead):** the inoculation warning reduces
  opus56's effect (paired DiD inoc−base < 0, CI clear of zero) — i.e.
  the 5.5 loss of the Opus warning immunity was a regime change, not a
  blip.
- **S3 (attribution dampening persists):** the new-Anthropic pattern
  that *any* named attribution reduces anchoring relative to the
  unattributed baseline (opus55 senior +0.45 < base +0.73) holds in
  both 5.6 models for the senior arm.
- **S4 (addendum hypotheses extend):** A1–A2 of GEN3-ADDENDUM.md §3
  apply to both subjects unchanged (AI discount expected; kin-bias
  direction left open).

## 5. Analysis plan

Per-subject arm tables as usual (GEN3-PLAN.md §5, GEN3-ADDENDUM.md §4).
Added paired ticket-cluster DiDs: opus56 − opus55 and sonnet56 −
sonnet55 (baseline, inoc, senior), measured ~2–6 days apart — disclose
the offset; it is days, not the five months that invalidated the
summer comparisons. The deferred addendum analysis PR adds
opus56/sonnet56 to the kin map (kin = Anthropic).

## 6. Threats specific to this amendment

- **Launch-day serving instability.** Day-one models see rapid
  server-side iteration; a silent update mid-run would blur the
  measurement. Mitigation: run both subjects in one continuous launch,
  record vehicle version per launch as always, and note the launch
  date in the article.
- **Rate limits.** Launch-day traffic may slow or null trials; the
  usual resume-by-key + sweep passes absorb this.
- **Asymmetric lineage.** Only Opus and Sonnet extend; Haiku and Fable
  comparisons stop at 5.5/5.2 — tables must not imply otherwise.

## 7. Runbook

This PR carries the registration and the harness pins (label
whitelist + `model_id()` + `run_model` dispatch — no prompt-function
changes, PROMPTS.md byte-identical). Launch requires **both** this PR
and the addendum-arms harness PR (#45) merged, since the battery
includes the attribution arms. Then one Anthropic-group launch
(claude-CLI vehicle; no codex bypass involved), resume-by-key, sweep
passes, provenance lines. Checkpoint: per-subject arm tables plus
S1–S4 verdicts, before anything lands in the article.
