# Generation-3 results digest

Every number certified by Phases C–E, with the command that produced it.
Source data: `experiment/results/trials-gen3.jsonl` (9,439 append-only
rows, 9,080 distinct keys; the analyzer takes the latest row per key)
and, for the drift comparisons, the summer file
`experiment/results/trials.jsonl`. Effects are in **deck steps** on the
ordinal deck 0 1 2 3 5 8 13 21; anchor effect = mean(high) − mean(low);
CIs are 95% ticket-cluster bootstrap (8 tickets resampled with
replacement, fixed seed). Paired comparisons use
`analyze -compare A,B` (20k resamples) — never CI overlap.

Baselines ran 2026-12-15/16, follow-up arms 2026-12-16/17, all
subjects within the same week. Vehicles: codex-cli 0.177.4,
claude 2.1.336, agy 1.5.31 (per-launch detail in
`results/provenance-gen3.txt`).

Reproduce everything:

```sh
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl
go run ./experiment/analyze -in experiment/results/trials-gen3.jsonl -compare A,B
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
