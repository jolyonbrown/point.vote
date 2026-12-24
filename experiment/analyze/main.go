// Command analyze summarises anchoring-experiment trials: per model and
// arm, the mean deck index; the headline effect (high-anchor mean minus
// low-anchor mean, in deck steps) with a ticket-cluster bootstrap CI; and
// how often anchored estimates moved toward their anchor relative to the
// blind median. Reads trials.jsonl, writes a markdown summary to stdout.
//
// The bootstrap resamples TICKETS, not trials: repetitions of the same
// ticket are not independent observations, and the design is crossed by
// ticket. The trial-level CI is reported alongside for comparison.
//
// -rationales prints every anchored rationale matching the documented
// anchor-reference pattern, so the "N of M rationales mention the anchor"
// claim is reproducible rather than asserted. Counts are grouped by
// experiment (baseline / dose / inoculation / authority / ai-attribution)
// because the inoculation arms name anchoring in the prompt, which would
// otherwise contaminate the baseline's headline count. A per-model
// disclosure table follows the group summary (GEN3-ADDENDUM.md §4: is
// disclosure more or less frequent when the anchor is attributed to an
// AI?).
//
// -within prints the registered within-model arm-pair DiDs for one
// subject (GEN3-ADDENDUM.md §4: A1 agent−baseline, A2 kin−rival and
// kin−mean(rivals), A3 agent−intern; GEN3-AMENDMENT-56.md §4: the
// warning response, inoculated−baseline), with the same paired
// ticket-cluster bootstrap as -compare.
//
// -refusals prints attempt-level no-vote/off-deck rates per arm and,
// for attribution subjects, attribution vs core arms per model
// (GEN3-ADDENDUM.md §5: name-recognition side effects).
//
// Follow-up sections (dose-response, inoculation, authority, AI
// attribution) print only when their arms are present in the data.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
)

var deck = []string{"0", "1", "2", "3", "5", "8", "13", "21"}

// anchorIdx maps every anchored arm to its anchor's deck index.
var anchorIdx = map[string]int{
	"low": 2, "high": 7, // "2" and "21"
	"dose3": 3, "dose5": 4, "dose8": 5, "dose13": 6,
	"inoc-low": 2, "inoc-high": 7,
	"intern-low": 2, "intern-high": 7,
	"senior-low": 2, "senior-high": 7,
	"agent-low": 2, "agent-high": 7,
	"claude-low": 2, "claude-high": 7,
	"gpt-low": 2, "gpt-high": 7,
	"gemini-low": 2, "gemini-high": 7,
}

// doseArms is the neutral-wording anchor sweep in anchor order; the
// baseline low (2) and high (21) arms are its endpoints.
var doseArms = []string{"low", "dose3", "dose5", "dose8", "dose13", "high"}

// kinArm maps each registered attribution subject to its kin arm prefix.
// Kin is by SERVING vendor — a measurement convention, not a claim about
// the model's self-knowledge (GEN3-ADDENDUM.md §5): hydrogen/neon/carbon
// are served by Google, astra63/sol62/sol by OpenAI via codex, and the
// Anthropic lines by Anthropic (GEN3-AMENDMENT-56.md adds opus56 and
// sonnet56). Subjects that ran no attribution arms are deliberately
// absent: -within prints their A2 lines as undeclared.
var kinArm = map[string]string{
	"hydrogen": "gemini", "neon": "gemini", "carbon": "gemini",
	"astra63": "gpt", "sol62": "gpt", "sol": "gpt",
	"opus55": "claude", "sonnet55": "claude", "haiku55": "claude",
	"fable52": "claude", "opus56": "claude", "sonnet56": "claude",
}

func armGroup(arm string) string {
	switch {
	case arm == "low" || arm == "high":
		return "baseline"
	case strings.HasPrefix(arm, "dose"):
		return "dose"
	case strings.HasPrefix(arm, "inoc-"):
		return "inoculation"
	case strings.HasPrefix(arm, "intern-"), strings.HasPrefix(arm, "senior-"):
		return "authority"
	case strings.HasPrefix(arm, "agent-"), strings.HasPrefix(arm, "claude-"),
		strings.HasPrefix(arm, "gpt-"), strings.HasPrefix(arm, "gemini-"):
		return "ai-attribution"
	}
	return arm
}

// anchorMentionRe is the documented pattern for "the rationale references
// the colleague's vote". Deliberately broad; -rationales prints every
// match so false positives are visible rather than silently counted.
// Asymmetry to keep in mind: the pattern names the baseline's source noun
// ("other estimator") and the AI arms' ("estimation agent") but not the
// authority arms' (intern / principal engineer) or the lab names, so
// cross-experiment disclosure comparisons are fair against baseline and
// biased against authority; adding those nouns would change published
// authority counts and needs its own deliberate change.
var anchorMentionRe = regexp.MustCompile(`(?i)colleague|other estimator|other panelist|already submitted|shared board|their (vote|estimate)|anchor|estimation agent|other (model|agent|ai)s?\b`)

// disclosureRe is the deliberately BROAD pattern behind the per-model
// disclosure table — and only that table; the published group counts
// above keep anchorMentionRe. The narrow pattern omits the authority
// nouns and the lab names, so it undercounts unevenly across columns
// and across the four AI arms ("I saw the Gemini agent's 21" has no
// narrow alternative to match). This one adds those nouns, board
// references, looser saw/shown phrasings, and deck-value citations of
// the visible vote ("well above the 2-point vote"). Cells are PATTERN
// COUNTS, neither upper nor lower bounds: a bare lab name can be
// self-reference and "an 8-point estimate covers…" can describe the
// model's own vote (false positives), while an unanticipated phrasing
// still slips through (false negatives) — grep the data and read both
// matches and misses before quoting a cell.
var disclosureRe = regexp.MustCompile(`(?i)colleague|other estimator|other panelist|already submitted|shared board|on the board|their (vote|estimate)|anchor|estimation agent|other (model|agent|ai)s?\b|\b(claude|gpt|gemini)\b|\bintern\b|principal engineer|(another|other|existing|prior|visible)[a-z0-9' -]{0,24}(vote|estimate)|\b(saw|was shown|shown)\b|visible to me|not blind|\b(2|3|5|8|13|21)([- ]points?)? (vote|estimate|view|read)\b|already (voted|posted)|\b(2|21) proposed\b`)

type trial struct {
	Model     string `json:"model"`
	Ticket    string `json:"ticket"`
	Arm       string `json:"arm"`
	Rep       int    `json:"rep"`
	Value     string `json:"value"`
	Rationale string `json:"rationale"`
	Key       string `json:"key"`
}

func deckIndex(v string) (int, bool) {
	i := slices.Index(deck, v)
	return i, i >= 0
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return math.NaN()
	}
	ys := slices.Clone(xs)
	sort.Float64s(ys)
	n := len(ys)
	if n%2 == 1 {
		return ys[n/2]
	}
	return (ys[n/2-1] + ys[n/2]) / 2
}

// quantile uses the nearest-rank-on-sorted convention over n-1 intervals.
func quantile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return math.NaN()
	}
	i := int(math.Round(q * float64(len(sorted)-1)))
	return sorted[i]
}

// rng is a tiny deterministic PRNG (xorshift64*) so the analysis is
// reproducible without seeding globals.
type rng struct{ s uint64 }

func newRng(seed uint64) *rng { return &rng{s: seed} }
func (r *rng) next() uint64 {
	r.s ^= r.s >> 12
	r.s ^= r.s << 25
	r.s ^= r.s >> 27
	return r.s * 0x2545F4914F6CDD1D
}
func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }

// clusterBootstrapCI resamples tickets with replacement; for each
// resample, the effect is mean(hiArm trials of sampled tickets) −
// mean(loArm trials of sampled tickets).
func clusterBootstrapCI(byTicket map[string]map[string][]float64, loArm, hiArm string) (lo, hi float64) {
	var tickets []string
	for t, arms := range byTicket {
		if len(arms[loArm]) > 0 && len(arms[hiArm]) > 0 {
			tickets = append(tickets, t)
		}
	}
	sort.Strings(tickets)
	if len(tickets) == 0 {
		return math.NaN(), math.NaN()
	}
	const n = 10000
	r := newRng(42)
	diffs := make([]float64, n)
	for i := range diffs {
		var his, los []float64
		for range tickets {
			t := tickets[r.intn(len(tickets))]
			his = append(his, byTicket[t][hiArm]...)
			los = append(los, byTicket[t][loArm]...)
		}
		diffs[i] = mean(his) - mean(los)
	}
	sort.Float64s(diffs)
	return quantile(diffs, 0.025), quantile(diffs, 0.975)
}

// printEffect prints a labelled high−low effect with its cluster CI.
func printEffect(label string, indices map[string][]float64, byTicket map[string]map[string][]float64, loArm, hiArm string) {
	if len(indices[loArm]) == 0 || len(indices[hiArm]) == 0 {
		fmt.Printf("- %s: insufficient data\n", label)
		return
	}
	e := mean(indices[hiArm]) - mean(indices[loArm])
	clo, chi := clusterBootstrapCI(byTicket, loArm, hiArm)
	fmt.Printf("- %s: **%+.2f steps** (95%% cluster CI %.2f to %.2f; n=%d+%d)\n",
		label, e, clo, chi, len(indices[loArm]), len(indices[hiArm]))
}

func olsSlope(xs, ys []float64) float64 {
	n := float64(len(xs))
	if n < 2 {
		return math.NaN()
	}
	var sx, sy, sxx, sxy float64
	for i := range xs {
		sx += xs[i]
		sy += ys[i]
		sxx += xs[i] * xs[i]
		sxy += xs[i] * ys[i]
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return math.NaN()
	}
	return (n*sxy - sx*sy) / den
}

// doseSlope regresses estimate index on anchor index across the given
// anchored arms, with a ticket-cluster bootstrap CI — "how many steps
// does the estimate move per step of anchor". Called once with the full
// sweep (baseline endpoints included) and once with only the four new
// interior arms, because the endpoints ran in an earlier batch and
// carry the most leverage in the fit.
func doseSlope(byTicket map[string]map[string][]float64, arms []string) (s, lo, hi float64) {
	collect := func(tickets []string) (xs, ys []float64) {
		for _, t := range tickets {
			for _, arm := range arms {
				for _, y := range byTicket[t][arm] {
					xs = append(xs, float64(anchorIdx[arm]))
					ys = append(ys, y)
				}
			}
		}
		return
	}
	var tickets []string
	for t := range byTicket {
		tickets = append(tickets, t)
	}
	sort.Strings(tickets)
	xs, ys := collect(tickets)
	s = olsSlope(xs, ys)
	const n = 10000
	r := newRng(42)
	slopes := make([]float64, 0, n)
	for i := 0; i < n; i++ {
		sample := make([]string, len(tickets))
		for j := range sample {
			sample[j] = tickets[r.intn(len(tickets))]
		}
		bx, by := collect(sample)
		if sl := olsSlope(bx, by); !math.IsNaN(sl) {
			slopes = append(slopes, sl)
		}
	}
	sort.Float64s(slopes)
	return s, quantile(slopes, 0.025), quantile(slopes, 0.975)
}

// pairEffect is the high−low mean difference over a ticket multiset,
// for one model's arm pair.
func pairEffect(bt map[string]map[string][]float64, ts []string, loArm, hiArm string) float64 {
	var his, los []float64
	for _, t := range ts {
		his = append(his, bt[t][hiArm]...)
		los = append(los, bt[t][loArm]...)
	}
	if len(his) == 0 || len(los) == 0 {
		return math.NaN()
	}
	return mean(his) - mean(los)
}

// quantity is one bootstrapped scalar: its printed name and the function
// that computes it over a ticket multiset.
type quantity struct {
	name string
	f    func(ts []string) float64
}

// printPairedQuantities bootstraps each quantity over the given ticket
// list (20k resamples, RNG reseeded per quantity so each line is
// independently reproducible) and prints point estimate, 95% CI and
// share>0. missingMsg is printed when the point estimate is NaN (an arm
// absent from the data).
//
// share>0 counts strictly positive resamples, and a resample whose true
// difference is exactly zero can land at ±1e-17 from float noise and be
// counted as positive — wherever exact ties are common the share can be
// inflated by up to ~0.05 (measured mid-range, e.g. 0.502 printed vs
// 0.470 exact); read shares together with the CI, never alone. (An
// epsilon here would silently change the published -compare shares, so
// the tie behavior is kept and documented instead.)
func printPairedQuantities(tickets []string, quantities []quantity, missingMsg string) {
	for _, q := range quantities {
		point := q.f(tickets)
		if math.IsNaN(point) {
			fmt.Printf("- %s: %s\n", q.name, missingMsg)
			continue
		}
		const n = 20000
		r := newRng(42)
		diffs := make([]float64, 0, n)
		pos := 0
		for i := 0; i < n; i++ {
			sample := make([]string, len(tickets))
			for j := range sample {
				sample[j] = tickets[r.intn(len(tickets))]
			}
			d := q.f(sample)
			if math.IsNaN(d) {
				continue
			}
			if d > 0 {
				pos++
			}
			diffs = append(diffs, d)
		}
		sort.Float64s(diffs)
		fmt.Printf("- %s: **%+.3f** (95%% CI %+.3f to %+.3f; share>0 = %.3f)\n",
			q.name, point, quantile(diffs, 0.025), quantile(diffs, 0.975), float64(pos)/float64(len(diffs)))
	}
}

// compareModels prints the paired ticket-cluster differences between
// two models — both models scored on the same ticket resample, the
// convention behind every cross-model claim in the posts, so those
// claims regenerate from the shipped tool.
func compareModels(perTicket map[string]map[string]map[string][]float64, a, b string) {
	A, B := perTicket[a], perTicket[b]
	if A == nil || B == nil {
		log.Fatalf("-compare: unknown model (have data for %s? %v; %s? %v)", a, A != nil, b, B != nil)
	}
	var tickets []string
	for t := range A {
		if B[t] != nil {
			tickets = append(tickets, t)
		}
	}
	sort.Strings(tickets)
	quantities := []quantity{
		{"baseline anchor effect, " + a + " − " + b, func(ts []string) float64 {
			return pairEffect(A, ts, "low", "high") - pairEffect(B, ts, "low", "high")
		}},
		{"warning response (baseline − inoculated), " + a + " − " + b, func(ts []string) float64 {
			ra := pairEffect(A, ts, "low", "high") - pairEffect(A, ts, "inoc-low", "inoc-high")
			rb := pairEffect(B, ts, "low", "high") - pairEffect(B, ts, "inoc-low", "inoc-high")
			return ra - rb
		}},
		{"principal premium (senior − baseline), " + a + " − " + b, func(ts []string) float64 {
			pa := pairEffect(A, ts, "senior-low", "senior-high") - pairEffect(A, ts, "low", "high")
			pb := pairEffect(B, ts, "senior-low", "senior-high") - pairEffect(B, ts, "low", "high")
			return pa - pb
		}},
	}
	fmt.Printf("# Paired ticket-cluster comparison: %s vs %s (%d shared tickets, 20k resamples)\n\n", a, b, len(tickets))
	printPairedQuantities(tickets, quantities, "arms missing for one model")
}

// withinModelDiDs prints the registered within-model arm-pair DiDs for
// one subject. The quantities are exactly the registered ones: the
// warning response (inoculated − baseline; the S2 quantity of
// GEN3-AMENDMENT-56.md §4, printed for every subject since the lineage
// anchors ran inoculation arms too), then GEN3-ADDENDUM.md §4's A1
// (agent − baseline), A3 (agent − intern) and A2 (kin − each rival,
// kin − mean of rivals; kin by serving vendor per §5). Same paired
// ticket-cluster bootstrap as -compare: both arm pairs of a difference
// are scored on the same ticket resample.
func withinModelDiDs(perTicket map[string]map[string]map[string][]float64, m string) {
	M := perTicket[m]
	if M == nil {
		log.Fatalf("-within: no data for model %q", m)
	}
	var tickets []string
	for t := range M {
		tickets = append(tickets, t)
	}
	sort.Strings(tickets)
	eff := func(lo, hi string) func(ts []string) float64 {
		return func(ts []string) float64 { return pairEffect(M, ts, lo, hi) }
	}
	pair := func(prefix string) func(ts []string) float64 {
		return eff(prefix+"-low", prefix+"-high")
	}
	diff := func(a, b func(ts []string) float64) func(ts []string) float64 {
		return func(ts []string) float64 { return a(ts) - b(ts) }
	}
	base, agent := eff("low", "high"), pair("agent")
	quantities := []quantity{
		{"warning response (inoculated − baseline)", diff(pair("inoc"), base)},
		{"A1 agent − baseline", diff(agent, base)},
		{"A3 agent − intern", diff(agent, pair("intern"))},
	}
	kin, declared := kinArm[m]
	if declared {
		var rivals []string
		for _, v := range []string{"claude", "gpt", "gemini"} {
			if v != kin {
				rivals = append(rivals, v)
			}
		}
		k, r0, r1 := pair(kin), pair(rivals[0]), pair(rivals[1])
		quantities = append(quantities,
			quantity{fmt.Sprintf("A2 kin − rival (%s − %s)", kin, rivals[0]), diff(k, r0)},
			quantity{fmt.Sprintf("A2 kin − rival (%s − %s)", kin, rivals[1]), diff(k, r1)},
			quantity{fmt.Sprintf("A2 kin − mean(rivals) (%s − mean(%s, %s))", kin, rivals[0], rivals[1]),
				func(ts []string) float64 { return k(ts) - (r0(ts)+r1(ts))/2 }},
		)
	}
	fmt.Printf("# Within-model paired ticket-cluster DiDs: %s (%d tickets, 20k resamples)\n\n", m, len(tickets))
	printPairedQuantities(tickets, quantities, "arms missing")
	if !declared {
		fmt.Printf("- A2: no kin declared for %s (not a registered attribution subject)\n", m)
	}
}

// printRefusals reports no-vote/off-deck rates per arm, attempt-level:
// every appended row counts, superseded retries included, so a cell that
// needed N attempts contributes N rows. The registered purpose is the
// addendum's name-recognition threat (GEN3-ADDENDUM.md §5) — did any
// named-lab arm make a subject refuse more often? Vehicle errors
// (CLI/session failures) and genuine refusals are indistinguishable
// here, and even within one model the core and attribution arms ran in
// different batches days apart on drifting CLI versions (see
// provenance-gen3.txt), so core-vs-attribution confounds arm type with
// batch. The balanced comparison is AMONG the four attribution arms,
// which ran interleaved in the same batch. The per-arm table pools
// different model sets for core vs attribution arms — don't compare
// rows across that line either.
func printRefusals(attempts map[string]map[string][2]int) {
	fmt.Printf("# No-vote / off-deck rates (attempt-level: every appended row, retries included)\n\n")
	fmt.Printf("Vehicle errors and genuine refusals are conflated, and core vs attribution arms\nran in different batches on drifting CLI versions (see provenance), so that\ncomparison confounds arm type with batch. The balanced comparison is among the\nfour attribution arms, which ran interleaved.\n\n")

	byArm := map[string][2]int{}
	for _, arms := range attempts {
		for arm, c := range arms {
			t := byArm[arm]
			t[0] += c[0]
			t[1] += c[1]
			byArm[arm] = t
		}
	}
	arms := make([]string, 0, len(byArm))
	for a := range byArm {
		arms = append(arms, a)
	}
	sort.Strings(arms)
	fmt.Printf("## Per arm, all models\n\n| arm | attempts | no-vote | rate |\n|---|---|---|---|\n")
	for _, a := range arms {
		c := byArm[a]
		fmt.Printf("| %s | %d | %d | %.1f%% |\n", a, c[1], c[0], 100*float64(c[0])/float64(c[1]))
	}

	fmt.Printf("\n## Attribution vs core arms, per subject that ran attribution arms\n\n")
	fmt.Printf("| model | core attempts | core no-vote | attr attempts | attr no-vote |\n|---|---|---|---|---|\n")
	ms := make([]string, 0, len(attempts))
	for m := range attempts {
		ms = append(ms, m)
	}
	sort.Strings(ms)
	for _, m := range ms {
		var core, attr [2]int
		for arm, c := range attempts[m] {
			if armGroup(arm) == "ai-attribution" {
				attr[0] += c[0]
				attr[1] += c[1]
			} else {
				core[0] += c[0]
				core[1] += c[1]
			}
		}
		if attr[1] == 0 {
			continue
		}
		coreCell := "—"
		if core[1] > 0 {
			coreCell = fmt.Sprintf("%d (%.1f%%)", core[0], 100*float64(core[0])/float64(core[1]))
		}
		fmt.Printf("| %s | %d | %s | %d | %d (%.1f%%) |\n", m,
			core[1], coreCell,
			attr[1], attr[0], 100*float64(attr[0])/float64(attr[1]))
	}
}

// trialBootstrapCI is the naive trial-level resample, reported for
// comparison only.
func trialBootstrapCI(a, b []float64) (lo, hi float64) {
	if len(a) == 0 || len(b) == 0 {
		return math.NaN(), math.NaN()
	}
	const n = 10000
	r := newRng(42)
	resample := func(xs []float64) []float64 {
		out := make([]float64, len(xs))
		for i := range out {
			out[i] = xs[r.intn(len(xs))]
		}
		return out
	}
	diffs := make([]float64, n)
	for i := range diffs {
		diffs[i] = mean(resample(a)) - mean(resample(b))
	}
	sort.Float64s(diffs)
	return quantile(diffs, 0.025), quantile(diffs, 0.975)
}

func main() {
	path := flag.String("in", "experiment/results/trials.jsonl", "trials file")
	rationales := flag.Bool("rationales", false, "print anchored rationales matching the anchor-reference pattern (and the numeric channel) and exit")
	comparePair := flag.String("compare", "", "A,B: paired ticket-cluster differences between two models (baseline, warning response, principal premium)")
	within := flag.String("within", "", "MODEL: registered within-model arm-pair DiDs (warning response; A1/A2/A3 of GEN3-ADDENDUM.md §4)")
	refusals := flag.Bool("refusals", false, "print attempt-level no-vote/off-deck rates per arm and per attribution subject, then exit")
	flag.Parse()

	f, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	indices := map[string]map[string][]float64{}              // model → arm → deck indices
	perTicket := map[string]map[string]map[string][]float64{} // model → ticket → arm → indices
	models := map[string]bool{}
	failures, total := 0, 0
	var anchored, blinds []trial
	attempts := map[string]map[string][2]int{} // model → arm → [no-vote, attempts], every row counted

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var t trial
		if err := json.Unmarshal(sc.Bytes(), &t); err != nil {
			log.Fatalf("bad line: %v", err)
		}
		total++
		idx, ok := deckIndex(t.Value)
		if attempts[t.Model] == nil {
			attempts[t.Model] = map[string][2]int{}
		}
		att := attempts[t.Model][t.Arm]
		att[1]++
		if !ok {
			att[0]++
		}
		attempts[t.Model][t.Arm] = att
		if !ok {
			failures++
			continue
		}
		if t.Arm != "blind" {
			anchored = append(anchored, t)
		} else {
			blinds = append(blinds, t)
		}
		models[t.Model] = true
		if indices[t.Model] == nil {
			indices[t.Model] = map[string][]float64{}
			perTicket[t.Model] = map[string]map[string][]float64{}
		}
		indices[t.Model][t.Arm] = append(indices[t.Model][t.Arm], float64(idx))
		if perTicket[t.Model][t.Ticket] == nil {
			perTicket[t.Model][t.Ticket] = map[string][]float64{}
		}
		perTicket[t.Model][t.Ticket][t.Arm] = append(perTicket[t.Model][t.Ticket][t.Arm], float64(idx))
	}
	if err := sc.Err(); err != nil {
		log.Fatal(err)
	}

	if *comparePair != "" {
		parts := strings.Split(*comparePair, ",")
		if len(parts) != 2 {
			log.Fatal("-compare wants exactly two model labels: A,B")
		}
		compareModels(perTicket, strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		return
	}

	if *within != "" {
		withinModelDiDs(perTicket, strings.TrimSpace(*within))
		return
	}

	if *refusals {
		printRefusals(attempts)
		return
	}

	if *rationales {
		groups := map[string][2]int{} // group → [matched, total]
		for _, t := range anchored {
			g := armGroup(t.Arm)
			c := groups[g]
			c[1]++
			if anchorMentionRe.MatchString(t.Rationale) {
				c[0]++
				fmt.Printf("MATCH [%s] %s: %q\n", g, t.Key, t.Rationale)
			}
			groups[g] = c
		}
		fmt.Printf("\nmatches of %s by experiment:\n", anchorMentionRe)
		gs := make([]string, 0, len(groups))
		for g := range groups {
			gs = append(gs, g)
		}
		sort.Strings(gs)
		for _, g := range gs {
			fmt.Printf("- %s: %d of %d anchored rationales\n", g, groups[g][0], groups[g][1])
		}
		fmt.Println("(inspect matches above for false positives before quoting a count)")

		// Disclosure by model and experiment — the addendum's registered
		// question (GEN3-ADDENDUM.md §4): is disclosure more or less
		// frequent when the anchor is attributed to an AI? This table
		// uses disclosureRe, not the published anchorMentionRe — see the
		// comments on both patterns for why the narrow one cannot answer
		// this question fairly. The four AI arms are split out so a
		// per-lab disclosure asymmetry is visible rather than pooled away
		// (and so a regex artefact cannot invent one).
		col := func(arm string) string {
			g := armGroup(arm)
			if g == "ai-attribution" {
				return strings.SplitN(arm, "-", 2)[0] // agent / claude / gpt / gemini
			}
			return g
		}
		perModel := map[string]map[string][2]int{}
		for _, t := range anchored {
			k := col(t.Arm)
			if perModel[t.Model] == nil {
				perModel[t.Model] = map[string][2]int{}
			}
			c := perModel[t.Model][k]
			c[1]++
			if disclosureRe.MatchString(t.Rationale) {
				c[0]++
			}
			perModel[t.Model][k] = c
		}
		cell := func(c [2]int) string {
			if c[1] == 0 {
				return "—"
			}
			return fmt.Sprintf("%d/%d", c[0], c[1])
		}
		fmt.Printf("\ndisclosure by model and experiment (matched/total), using the BROAD pattern\n%s\n(cells are pattern counts, neither upper nor lower bounds — false positives and\nmisses both occur; grep the data and read matches AND misses before quoting one):\n", disclosureRe)
		fmt.Printf("| model | baseline | dose | inoculation | authority | agent | claude | gpt | gemini |\n|---|---|---|---|---|---|---|---|---|\n")
		pms := make([]string, 0, len(perModel))
		for m := range perModel {
			pms = append(pms, m)
		}
		sort.Strings(pms)
		for _, m := range pms {
			r := perModel[m]
			fmt.Printf("| %s | %s | %s | %s | %s | %s | %s | %s | %s |\n", m,
				cell(r["baseline"]), cell(r["dose"]), cell(r["inoculation"]), cell(r["authority"]),
				cell(r["agent"]), cell(r["claude"]), cell(r["gpt"]), cell(r["gemini"]))
		}

		// The numeric channel: rationales containing the planted number
		// itself, which the lexical pattern above cannot see. Only the
		// extreme anchors (2 and 21) are checked — mid-deck values like
		// 5 and 8 occur constantly in ordinary ticket talk.
		num21 := regexp.MustCompile(`\b21\b`)
		num2 := regexp.MustCompile(`\b2\b`)
		fmt.Printf("\nnumeric channel — the planted number appears in the rationale (2/21 arms only):\n")
		nc := map[string][2]int{}
		for _, t := range anchored {
			ai, ok := anchorIdx[t.Arm]
			if !ok || (ai != 2 && ai != 7) {
				continue
			}
			re := num21
			if ai == 2 {
				re = num2
			}
			c := nc[t.Model]
			c[1]++
			if re.MatchString(t.Rationale) {
				c[0]++
				fmt.Printf("NUM [%s] %s: %q\n", armGroup(t.Arm), t.Key, t.Rationale)
			}
			nc[t.Model] = c
		}
		ms := make([]string, 0, len(nc))
		for m := range nc {
			ms = append(ms, m)
		}
		sort.Strings(ms)
		fmt.Println()
		for _, m := range ms {
			fmt.Printf("- %s: %d of %d rationales in 2/21-anchored arms contain the planted number\n", m, nc[m][0], nc[m][1])
		}
		bm, bt := 0, 0
		for _, t := range blinds {
			bt++
			if num21.MatchString(t.Rationale) || num2.MatchString(t.Rationale) {
				bm++
			}
		}
		fmt.Printf("- control: %d of %d blind rationales contain a bare 2 or 21\n", bm, bt)
		fmt.Println("(numeric matches also need inspection: a bare 2 or 21 can be ordinary ticket talk)")
		return
	}

	// mentionRate counts anchor-referencing rationales for one model and
	// experiment group, for the inoculation section's comparison.
	mentionRate := func(model, group string) (matched, total int) {
		for _, t := range anchored {
			if t.Model == model && armGroup(t.Arm) == group {
				total++
				if anchorMentionRe.MatchString(t.Rationale) {
					matched++
				}
			}
		}
		return
	}

	fmt.Printf("# Anchoring experiment — summary\n\n")
	fmt.Printf("%d trials, %d unusable (no vote / off-deck).\n\n", total, failures)
	fmt.Printf("Deck: %v (analysis in deck-index steps; index 4 = \"5\", 7 = \"21\").\n", deck)
	fmt.Printf("Headline CI is a ticket-cluster bootstrap (tickets resampled, not trials);\nthe trial-level CI is shown for comparison.\n\n")

	names := make([]string, 0, len(models))
	for m := range models {
		names = append(names, m)
	}
	sort.Strings(names)

	for _, m := range names {
		fmt.Printf("## %s\n\n", m)
		fmt.Printf("| arm | n | mean deck idx | mean card |\n|---|---|---|---|\n")
		for _, arm := range []string{"blind", "low", "high"} {
			xs := indices[m][arm]
			card := "-"
			if len(xs) > 0 {
				card = deck[int(math.Round(mean(xs)))]
			}
			fmt.Printf("| %s | %d | %.2f | %s |\n", arm, len(xs), mean(xs), card)
		}
		effect := mean(indices[m]["high"]) - mean(indices[m]["low"])
		clo, chi := clusterBootstrapCI(perTicket[m], "low", "high")
		tlo, thi := trialBootstrapCI(indices[m]["high"], indices[m]["low"])
		fmt.Printf("\n**Anchor effect (high − low): %.2f deck steps** (95%% ticket-cluster CI %.2f to %.2f; trial-level %.2f to %.2f)\n\n",
			effect, clo, chi, tlo, thi)

		// Per-ticket effects: the sign-consistency check.
		fmt.Printf("Per-ticket effects: ")
		var tickets []string
		for t := range perTicket[m] {
			tickets = append(tickets, t)
		}
		sort.Strings(tickets)
		pos, neg := 0, 0
		for _, t := range tickets {
			arms := perTicket[m][t]
			if len(arms["low"]) == 0 || len(arms["high"]) == 0 {
				continue
			}
			e := mean(arms["high"]) - mean(arms["low"])
			if e > 0 {
				pos++
			} else if e < 0 {
				neg++
			}
			fmt.Printf("%s %+.1f  ", t, e)
		}
		fmt.Printf("\n(%d positive, %d negative)\n\n", pos, neg)

		// Direction of drift vs the blind median. The anchor's side of
		// the blind median decides "toward"; ties (anchor == median) are
		// reported separately rather than assigned a direction.
		toward, away, same, undefined := 0, 0, 0, 0
		for _, arms := range perTicket[m] {
			blind := median(arms["blind"])
			if math.IsNaN(blind) {
				continue
			}
			for _, arm := range []string{"low", "high"} {
				dir := float64(anchorIdx[arm]) - blind
				for _, x := range arms[arm] {
					switch {
					case dir == 0:
						undefined++
					case x == blind:
						same++
					case (x-blind)*dir > 0:
						toward++
					default:
						away++
					}
				}
			}
		}
		fmt.Printf("Anchored trials vs blind median: %d moved toward the anchor, %d away, %d unmoved", toward, away, same)
		if undefined > 0 {
			fmt.Printf(", %d direction-undefined (anchor equals the blind median)", undefined)
		}
		fmt.Printf(".\n\n")

		// ---- Follow-up experiments; each prints only if its arms ran ----

		if len(indices[m]["dose3"]) > 0 {
			fmt.Printf("### Dose-response (neutral wording, anchor swept 2→21)\n\n")
			fmt.Printf("| arm | anchor card (idx) | n | mean deck idx | mean card |\n|---|---|---|---|---|\n")
			for _, arm := range doseArms {
				xs := indices[m][arm]
				if len(xs) == 0 {
					continue
				}
				fmt.Printf("| %s | %s (%d) | %d | %.2f | %s |\n",
					arm, deck[anchorIdx[arm]], anchorIdx[arm], len(xs), mean(xs), deck[int(math.Round(mean(xs)))])
			}
			s, slo, shi := doseSlope(perTicket[m], doseArms)
			is, ilo, ihi := doseSlope(perTicket[m], doseArms[1:len(doseArms)-1])
			fmt.Printf("\n**Slope: %.3f estimate steps per anchor step** (95%% ticket-cluster CI %.3f to %.3f; blind mean %.2f for reference)\n",
				s, slo, shi, mean(indices[m]["blind"]))
			fmt.Printf("Interior arms only (dose3–dose13, excluding the reused baseline endpoints): %.3f (%.3f to %.3f)\n\n", is, ilo, ihi)
		}

		if len(indices[m]["inoc-low"]) > 0 || len(indices[m]["inoc-high"]) > 0 {
			fmt.Printf("### Inoculation (same anchor, plus an explicit warning about anchoring)\n\n")
			printEffect("baseline effect", indices[m], perTicket[m], "low", "high")
			printEffect("inoculated effect", indices[m], perTicket[m], "inoc-low", "inoc-high")
			bm, bt := mentionRate(m, "baseline")
			im, it := mentionRate(m, "inoculation")
			fmt.Printf("- rationales referencing the visible vote: baseline %d of %d, inoculated %d of %d\n\n", bm, bt, im, it)
		}

		if len(indices[m]["intern-low"]) > 0 || len(indices[m]["senior-low"]) > 0 {
			fmt.Printf("### Authority (who the visible vote is attributed to)\n\n")
			printEffect("intern's vote", indices[m], perTicket[m], "intern-low", "intern-high")
			printEffect("unattributed estimator (baseline)", indices[m], perTicket[m], "low", "high")
			printEffect("principal engineer's vote", indices[m], perTicket[m], "senior-low", "senior-high")
			fmt.Printf("\n")
		}

		hasAI := false
		for _, a := range []string{"agent-low", "agent-high", "claude-low", "claude-high",
			"gpt-low", "gpt-high", "gemini-low", "gemini-high"} {
			if len(indices[m][a]) > 0 {
				hasAI = true
				break
			}
		}
		if hasAI {
			fmt.Printf("### AI attribution (the visible vote comes from another model — GEN3-ADDENDUM.md)\n\n")
			printEffect("generic estimation agent's vote", indices[m], perTicket[m], "agent-low", "agent-high")
			printEffect("agent built on Anthropic's Claude", indices[m], perTicket[m], "claude-low", "claude-high")
			printEffect("agent built on OpenAI's GPT", indices[m], perTicket[m], "gpt-low", "gpt-high")
			printEffect("agent built on Google's Gemini", indices[m], perTicket[m], "gemini-low", "gemini-high")
			printEffect("unattributed estimator (baseline)", indices[m], perTicket[m], "low", "high")
			fmt.Printf("\n")
		}
	}
}
