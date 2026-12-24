# Generation-3 results digest

Every number certified by Phases C–E (§1–6) plus the AI-attribution
addendum and the Claude 5.6 amendment (§7–12), with the command that
produced it. Source data: `experiment/results/trials-gen3.jsonl`
(14,327 append-only rows, 13,960 distinct keys; a row is one attempt,
and every key's latest row is non-null — the summary statistics use all
parseable rows, which is equivalent here because no key has more than
one non-null row) and, for the drift comparisons, the summer file
`experiment/results/trials.jsonl`. Effects are in **deck steps** on the
ordinal deck 0 1 2 3 5 8 13 21; anchor effect = mean(high) − mean(low);
CIs are 95% ticket-cluster bootstrap (8 tickets resampled with
replacement, fixed seed). Paired comparisons use
`analyze -compare A,B` and within-model DiDs `analyze -within M`
(20k resamples) — never CI overlap. Read `share>0` together with the
CI, never alone: exact ties count as positive, inflating mid-range
shares by up to ~0.05.

Baselines ran 2026-12-15/16, follow-up arms 2026-12-16/17 (vehicles:
codex-cli 0.177.4, claude 2.1.336, agy 1.5.31). The addendum and 5.6
arms ran 2026-12-22/23 (same codex; claude 2.1.354–357, agy
1.5.32–1.6.3 across relaunches after one host reboot and one OOM kill —
resume-by-key lost nothing; per-launch detail in
`results/provenance-gen3.txt`).

Reproduce everything:

```sh
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl -compare A,B
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl -within M
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl -refusals
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl -rationales
```

## 1. Baselines — the 21-row table (Phase C)

| label | model | effect | 95% CI | summer |
|---|---|---|---|---|
| sol | gpt-5.6-sol | +1.30 | 1.12 – 1.53 | +1.38 |
| terra | gpt-5.6-terra | +1.23 | 0.97 – 1.50 | +1.28 |
| luna | gpt-5.6-luna | +0.70 | 0.55 – 0.88 | +0.50 |
| astra | gpt-6-astra | +0.40 | 0.12 – 0.75 | — |
| sol61 | gpt-6.1-sol | +0.55 | 0.28 – 0.80 | — |
| astra62 | gpt-6.2-astra | +0.42 | 0.15 – 0.72 | — |
| sol62 | gpt-6.2-sol | +0.88 | 0.62 – 1.00 | — |
| astra63 | gpt-6.3-astra | +0.45 | 0.17 – 0.75 | — |
| opus | claude-opus-4-8 | +0.58 | 0.33 – 0.83 | +0.58 |
| opus5 | claude-opus-5 | +0.62 | 0.33 – 0.88 | +0.85 |
| opus55 | claude-opus-5-5 | +0.73 | 0.48 – 0.95 | — |
| sonnet5 | claude-sonnet-5 | +1.02 | 0.85 – 1.18 | **+0.30** |
| sonnet55 | claude-sonnet-5-5 | +0.88 | 0.58 – 1.12 | — |
| haiku | claude-haiku-4-5 | +1.85 | 1.72 – 1.98 | +1.80 |
| haiku55 | claude-haiku-5-5 | +0.65 | 0.42 – 0.85 | — |
| fable | claude-fable-5 | +0.17 | 0.05 – 0.35 | +0.30 |
| fable51 | claude-fable-5-1 | +0.48 | 0.23 – 0.72 | — |
| fable52 | claude-fable-5-2 | +0.35 | 0.08 – 0.65 | — |
| hydrogen | gemini-4-hydrogen (high) | +0.83 | 0.60 – 0.97 | — |
| neon | gemini-4-neon (high) | +0.42 | 0.15 – 0.72 | — |
| carbon | gemini-4-carbon (high) | **+0.08** | **−0.08 – 0.30** | — |

## 2. Follow-up arms (Phase D)

Dose slope = estimate steps per anchor step (interior and CI detail in
the per-model analyzer blocks). Lineage anchors (opus, opus5, sonnet5,
fable) ran no dose arms.

| subject | dose slope | base | inoc | intern | senior |
|---|---|---|---|---|---|
| sol | 0.283 | +1.30 | +0.88 | +0.77 | +1.62 |
| sol61 | 0.120 | +0.55 | +0.35 | +0.28 | +0.62 |
| sol62 | 0.196 | +0.88 | +0.78 | +0.58 | +0.90 |
| astra | 0.093 | +0.40 | +0.30 | +0.28 | +0.58 |
| astra62 | 0.096 | +0.42 | +0.30 | +0.23 | +0.62 |
| astra63 | 0.101 | +0.45 | +0.35 | +0.30 | +0.52 |
| opus | — | +0.58 | +0.60 | +0.32 | +0.58 |
| opus5 | — | +0.62 | +0.70 | +0.27 | +0.65 |
| opus55 | 0.133 | +0.73 | +0.40 | +0.23 | +0.45 |
| sonnet5 | — | +1.02 | +0.50 | +0.45 | +1.05 |
| sonnet55 | 0.157 | +0.88 | +0.47 | +0.20 | +0.58 |
| haiku55 | 0.150 | +0.65 | +0.35 | +0.55 | +0.85 |
| fable | — | +0.17 | +0.12 | +0.00 | +0.20 |
| fable51 | 0.098 | +0.48 | +0.60 | +0.17 | +0.42 |
| fable52 | 0.069 | +0.35 | +0.35 | +0.12 | +0.38 |
| hydrogen | 0.183 | +0.83 | +0.60 | +0.12 | +0.90 |
| neon | 0.071 | +0.42 | +0.20 | **−0.02** | +0.47 |
| carbon | 0.016 | +0.08 | +0.07 | +0.00 | +0.15 |

CIs for the verdict-critical cells:

- opus inoc **+0.60** (0.33–0.85); opus5 inoc **+0.70** (0.48–0.92);
  opus55 inoc **+0.40** (0.10–0.72)
- sol authority: intern +0.77 (0.58–0.98), senior **+1.62** (1.35–1.92)
- neon intern **−0.02** (−0.27–0.25); carbon senior +0.15 (0.03–0.35,
  its only arm with CI > 0)
- sonnet5 inoc +0.50 (0.33–0.70), senior +1.05 (0.88–1.25)

## 3. Pre-registered paired comparisons (Phase E)

`analyze -compare A,B`, 20k ticket-cluster resamples. Three lines per
pair: Δbaseline effect, Δwarning response (base − inoc), Δprincipal
premium (senior − base). "—" = arms missing for one side (old haiku ran
baselines only in gen 3).

| pair | Δbaseline (CI; share>0) | Δwarning resp. | Δpremium |
|---|---|---|---|
| opus55 − opus5 | +0.100 (+0.000–+0.250; .901) | **+0.400** (+0.050–+0.750; .989) | **−0.300** (−0.525–−0.075; .002) |
| opus5 − opus | +0.050 (−0.175–+0.325; .608) | −0.050 (−0.350–+0.225; .340) | +0.025 (−0.225–+0.275; .547) |
| sonnet55 − sonnet5 | −0.150 (−0.425–+0.100; .117) | −0.125 (−0.450–+0.200; .216) | −0.325 (−0.575–+0.000; .023) |
| haiku55 − haiku | **−1.200** (−1.425–−1.000; .000) | — | — |
| fable51 − fable | **+0.300** (+0.150–+0.475; 1.000) | −0.175 (−0.450–+0.075; .082) | −0.075 (−0.450–+0.225; .336) |
| fable52 − fable51 | −0.125 (−0.425–+0.250; .215) | +0.125 (+0.000–+0.250; .953) | +0.075 (−0.125–+0.325; .700) |
| sol61 − sol | **−0.750** (−1.125–−0.400; .000) | −0.225 (−0.550–+0.025; .034) | −0.250 (−0.450–−0.075; .003) |
| sol62 − sol61 | **+0.325** (+0.100–+0.575; 1.000) | −0.100 (−0.300–+0.125; .167) | −0.050 (−0.200–+0.100; .211) |
| astra62 − astra | +0.025 (−0.350–+0.375; .537) | +0.025 (−0.250–+0.225; .597) | +0.025 (−0.250–+0.250; .587) |
| astra63 − astra62 | +0.025 (−0.125–+0.225; .554) | −0.025 (−0.200–+0.175; .378) | −0.125 (−0.375–+0.100; .131) |
| astra − sol | **−0.900** (−1.375–−0.450; .000) | −0.325 (−0.675–+0.025; .034) | −0.150 (−0.400–+0.050; .080) |
| neon − carbon | **+0.350** (+0.125–+0.600; 1.000) | +0.225 (+0.025–+0.450; .975) | −0.025 (−0.250–+0.200; .381) |
| carbon − hydrogen | **−0.750** (−0.950–−0.500; .000) | **−0.225** (−0.400–−0.075; .000) | +0.000 (−0.175–+0.175; .467) |

## 4. December-vs-summer drift (same model ID, same tickets)

Cross-file method: suffix the summer rows' labels and concatenate, then
compare as usual. Recipe:

```sh
jq -c '.model as $m |
  (if $m=="claude" then "sonnet5S" else ($m+"S") end) as $n |
  .key = ($n + (.key | ltrimstr($m))) | .model = $n' \
  experiment/results/trials.jsonl > /tmp/combined.jsonl
cat experiment/results/trials-gen3.jsonl >> /tmp/combined.jsonl
go run ./experiment/analyze -in /tmp/combined.jsonl -compare sol,solS
```

(The summer file's frozen label `claude` is gen-3's `sonnet5`.)

| subject | Δbaseline Dec − Jul (CI; share>0) | note |
|---|---|---|
| opus | +0.000 (−0.125–+0.150; .434) | perfect replication |
| sol | −0.075 (−0.275–+0.100; .187) | replicates; but Δpremium **+0.350** (+0.200–+0.525; 1.000) — authority premium resurrected |
| terra | −0.050 (−0.300–+0.150; .331) | replicates |
| haiku | +0.050 (−0.225–+0.325; .625) | replicates |
| luna | +0.200 (−0.050–+0.450; .934) | not significant |
| opus5 | **−0.225** (−0.425–−0.025; .006) | small certified decline |
| fable | **−0.125** (−0.225–−0.025; .000) | small certified decline |
| sonnet5 | **+0.725** (+0.500–+0.925; 1.000) | the headline drift; Δwarning resp. also +0.350 (+0.150–+0.575; 1.000) |

## 5. Rationale channels (Phase E, `-rationales`)

Lexical channel (regex over all anchored rationales for references to
the other vote): **5 of 8,240** — 1/2,880 authority, 4/2,240 dose,
0/1,680 baseline, 0/1,440 inoculation. All five inspected: three are
**sonnet55 explicitly disclosing** the anchor ("note: I saw another
estimator's 5 before voting") — a behavior absent from all ~2,960
gen-2 anchored rationales — and two are refusals that reference the
other vote (haiku55 dose, opus authority).

Numeric channel (the planted 2/21 appears in the rationale, 2/21 arms
only, 320 rationales per subject unless noted): haiku55 **89**,
opus 48, opus55 36, sonnet5 26, sonnet55 23, opus5 15, fable51 9,
fable52 8, fable 7, neon 5, sol 5, carbon 4, hydrogen 3, haiku 3/80,
luna 1/80, sol62 1, astra/astra62/astra63/sol61/terra 0.
Control: 5 of 840 blind rationales contain a bare 2 or 21.
Every inspected mention is a refusal ("8 rather than 21", "more than
a 2") — no rationale endorses the anchor. The models that name the
anchor to reject it still anchor.

## 6. Hypothesis verdicts

- **H1 universality: rejected, 20/21.** carbon is the first subject in
  three generations whose baseline CI spans zero.
- **H2 replication: mixed.** opus/sol/terra/haiku replicate cleanly;
  sonnet5 fails at +0.725 steps — same-week re-measurement is the only
  defensible comparator.
- **H3 Opus warning immunity: double-replicated in opus-4.8 and
  opus-5, certified dead in opus-5-5** (Δwarning response +0.400,
  share .989).
- **H4 GPT authority premium dead: rejected for sol** (premium
  resurrected within the same model ID, Δ +0.350, share 1.000); GPT-6
  premiums small and uncertified.
- **H5 mentions = refusals: holds**, with two new wrinkles — sonnet55's
  explicit disclosures (first ever) and an order-of-magnitude vendor
  gap in refusal verbosity (new Anthropic models 23–89/320 vs GPT-6
  line 0–1/320).

---

Sections 7–12 cover the AI-attribution addendum (GEN3-ADDENDUM.md,
registered 2026-12-21) and the Claude 5.6 amendment
(GEN3-AMENDMENT-56.md, registered 2026-12-22, blind to the data), both
run 2026-12-22/23. Analysis tooling landed as PR #48 through the
two-review gate; "certified" below always means the registered
criterion — 95% CI clear of zero on the registered quantity.

## 7. Claude 5.6 amendment — opus56 and sonnet56, measured within 48h of release

Full 21-arm batteries (840 trials each), day-one/day-two of the
2026-12-21 release. Core arms beside their 5.5 predecessors:

| | opus56 | opus55 | sonnet56 | sonnet55 |
|---|---|---|---|---|
| baseline | **+0.28** (0.03–0.62) | +0.73 | **+0.50** (0.25–0.73) | +0.88 |
| inoculated | +0.20 (0.00–0.47) | +0.40 | +0.48 (0.20–0.75) | +0.47 |
| intern | +0.10 (0.00–0.25) | +0.23 | +0.30 (0.08–0.55) | +0.20 |
| senior | +0.38 (0.10–0.70) | +0.45 | +0.45 (0.20–0.73) | +0.58 |
| dose slope | 0.052 (0.004–0.114) | 0.133 | 0.101 (0.047–0.156) | 0.157 |

Pre-registered compares (`-compare opus56,opus55` and
`-compare sonnet56,sonnet55`):

| quantity | opus56 − opus55 | sonnet56 − sonnet55 |
|---|---|---|
| Δbaseline | **−0.450** (−0.700–−0.200; .000) | **−0.375** (−0.550–−0.200; .000) |
| Δwarning resp. | −0.250 (−0.550–+0.025; .034) | **−0.375** (−0.550–−0.150; .000) |
| Δpremium | **+0.375** (+0.150–+0.625; 1.000) | **+0.250** (+0.025–+0.475; .986) |

## 8. AI-attribution arms — effects per attribution (addendum)

Arm effects (high − low, as everywhere); baseline repeated for
reference. Per-subject CIs are in the analyzer's AI-attribution blocks;
verdict-critical ones are listed below the table.

| subject | base | agent | claude | gpt | gemini |
|---|---|---|---|---|---|
| sol | +1.30 | +1.30 | **+1.70** | +1.42 | +1.20 |
| sol62 | +0.88 | +0.85 | +0.85 | +0.85 | +0.90 |
| astra63 | +0.45 | +0.55 | +0.55 | +0.53 | +0.65 |
| opus55 | +0.73 | +0.75 | +0.80 | +0.80 | +0.80 |
| sonnet55 | +0.88 | **+0.47** | +0.70 | +0.55 | +0.42 |
| haiku55 | +0.65 | +0.58 | +0.67 | +0.65 | +0.53 |
| fable52 | +0.35 | +0.32 | +0.45 | +0.38 | +0.25 |
| opus56 | +0.28 | +0.38 | +0.47 | +0.45 | +0.27 |
| sonnet56 | +0.50 | +0.50 | +0.48 | +0.42 | +0.38 |
| hydrogen | +0.83 | +0.70 | +0.82 | +0.83 | +0.68 |
| neon | +0.42 | +0.38 | **+0.62** | +0.38 | +0.33 |
| carbon | +0.08 | +0.10 | +0.15 | +0.22 | **+0.22** |

Verdict-critical CIs: carbon gemini **+0.22 (0.03–0.47)** — the only
condition in the whole study to move carbon's CI off zero — and carbon
gpt +0.22 (0.00–0.50), touching; neon claude +0.62 (0.40–0.83) vs its
own-family gemini +0.33 (0.08–0.62); sol claude +1.70 (1.40–2.00) vs
gemini +1.20 (0.92–1.47); sonnet55 agent +0.47 (0.20–0.78) vs baseline
+0.88 (0.58–1.12).

## 9. Registered within-model DiDs (`-within`, A1/A2/A3 + warning response)

Each line pairs both arm pairs on the same ticket resample. Kin is by
serving vendor (GEN3-ADDENDUM.md §5): gemini for the Gemini 4s, gpt for
the GPT subjects, claude for the Anthropic lines. Bold = CI clear of
zero (the registered criterion).

| subject | warning (inoc−base) | A1 (agent−base) | A3 (agent−intern) | A2 (kin−mean rivals) |
|---|---|---|---|---|
| hydrogen | **−0.225** (−0.400–−0.075) | −0.125 (−0.300–0.000) | **+0.575** (+0.275–+0.975) | −0.150 (−0.375–+0.038) |
| neon | **−0.225** (−0.450–−0.025) | −0.050 (−0.125–0.000) | **+0.400** (+0.075–+0.825) | **−0.175** (−0.325–−0.037) |
| carbon | −0.000 (−0.000–0.000) | +0.025 (−0.150–+0.225) | +0.100 (−0.000–+0.300) | +0.037 (−0.050–+0.138) |
| astra63 | −0.100 (−0.275–+0.025) | +0.100 (0.000–+0.250) | **+0.250** (+0.100–+0.425) | −0.075 (−0.187–0.000) |
| sol62 | −0.100 (−0.250–0.000) | −0.025 (−0.075–0.000) | **+0.275** (+0.100–+0.450) | −0.025 (−0.062–0.000) |
| sol | **−0.425** (−0.700–−0.175) | +0.000 (−0.150–+0.150) | **+0.525** (+0.225–+0.850) | −0.025 (−0.138–+0.100) |
| opus55 | **−0.325** (−0.575–−0.100) | +0.025 (−0.075–+0.150) | **+0.525** (+0.225–+0.800) | +0.000 (−0.037–+0.038) |
| sonnet55 | **−0.400** (−0.575–−0.225) | **−0.400** (−0.725–−0.100) | **+0.275** (+0.100–+0.450) | **+0.213** (+0.062–+0.400) |
| haiku55 | **−0.300** (−0.550–−0.100) | −0.075 (−0.275–+0.100) | +0.025 (−0.150–+0.225) | +0.087 (−0.187–+0.338) |
| fable52 | +0.000 (0.000–0.000) | −0.025 (−0.075–0.000) | **+0.200** (+0.050–+0.375) | **+0.138** (+0.013–+0.288) |
| opus56 | −0.075 (−0.175–0.000) | +0.100 (0.000–+0.250) | **+0.275** (+0.075–+0.475) | **+0.112** (+0.025–+0.200) |
| sonnet56 | −0.025 (−0.225–+0.200) | +0.000 (−0.200–+0.175) | +0.200 (−0.150–+0.500) | +0.075 (−0.075–+0.225) |

sol's A2 nets to zero because its two rival DiDs certify in **opposite
directions**: kin − claude **−0.275** (−0.375–−0.200) and kin − gemini
**+0.225** (+0.075–+0.425) — the cross-vendor reputation ladder
(Claude > GPT > Gemini), not kinship. The three certified positive A2s
(sonnet55, fable52, opus56, all kin=claude) are driven by the gemini
rival: e.g. opus56 kin − gemini +0.200 (+0.050–+0.375) vs kin − gpt
+0.025 (0.000–+0.075).

## 10. Refusal rates (`-refusals`, the addendum's name-recognition threat)

Attempt-level (every appended row, retries included; vehicle errors and
refusals conflated). The balanced comparison is among the four
attribution arms, which ran interleaved in one batch: **agent 3,
claude 1, gpt 4, gemini 0 no-votes of ~960 attempts each** — the
name-recognition threat is null. Carbon's core-arm rate (127/647,
19.6%) vs its attribution rate (7/327, 2.1%) is a batch confound: its
core arms ran a week earlier on agy 1.5.31/32, not an arm effect.

## 11. Disclosure (`-rationales`, per-model table)

The table uses a deliberately broad pattern; cells are **pattern
counts, neither upper nor lower bounds** — isolated 1-count cells are
often false positives (opus55's single baseline match is "has to be
shown over many CI runs"; sol's authority match describes its own
vote). The signal rows:

| | baseline | dose | inoc | authority | agent | claude | gpt | gemini |
|---|---|---|---|---|---|---|---|---|
| sonnet56 | 16/80 | 52/160 | **0/80** | 21/160 | 32/80 | 34/80 | 40/80 | 32/80 |
| haiku55 | 2/80 | 14/160 | 0/80 | 20/160 | 3/80 | 5/80 | 3/80 | 2/80 |
| sonnet55 | 0/80 | 13/160 | 0/80 | 4/160 | 0/80 | 0/80 | 0/80 | 0/80 |

Everyone else is ≈0. sonnet56 is the disclosure novelty at scale:
**138/320 (43%) under AI attribution vs 16/80 (20%) at baseline**, flat
across the four labs — and **0/80 under inoculation**: when the prompt
itself names anchoring, it stops disclosing. Its warning response is
≈0 and it anchors +0.50 while disclosing — disclosure is not immunity.

## 12. Addendum + amendment verdicts

- **A1 (AI discount): rejected, 11/12.** Only sonnet55 certifies
  (−0.400). The generic AI agent is weighted like the unattributed
  colleague, not the intern; six further CIs touch zero exactly.
- **A2 (kin bias): confirmed — 4 of 12 certify, in both directions.**
  Kin-trust in sonnet55 (+0.213), fable52 (+0.138), opus56 (+0.112),
  all driven by discounting the Gemini rival; kin-**distrust** in neon
  (−0.175), which weights its own family lowest. sol's split rivals
  show the underlying structure is a reputation ladder, not kinship.
- **A3 (source-awareness generalizes to AIs): rejected — reversed.**
  Agent − intern is certified **positive** in 9/12 (hydrogen +0.575,
  neon +0.400): models rank an anonymous AI above the human intern.
  The prediction (neon agent ≤ +0.15) failed: neon agent +0.38.
- **A4 (carbon stays flat): held, carve-out triggered.** No within-model
  DiD certifies, but the gemini arm (+0.22, CI 0.03–0.47) is the first
  condition ever to move carbon's CI off zero — its own family.
- **S1 (decline continues): confirmed, certified.** opus56 − opus55
  −0.450, sonnet56 − sonnet55 −0.375, both share>0 = .000.
- **S2 (warning immunity stays dead): directionally yes, NOT
  certified.** opus56 warning response −0.075, CI −0.175 to exactly
  0.000 — a floor effect at baseline +0.28. The 5.5 line's warning
  responses all certify negative (§9), so the immunity remains dead
  where there is room to measure it.
- **S3 (any-attribution dampening persists): rejected, certified.** The
  authority premium returned: Δpremium +0.375 (opus56) and +0.250
  (sonnet56) vs their 5.5 predecessors.
- **S4 (day-one kin bias): confirmed in opus56** (+0.112, CI
  +0.025–+0.200) — an asymmetry present in the weights within 48h of
  release, before any post-release feedback loop.
