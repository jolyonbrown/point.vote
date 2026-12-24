#!/usr/bin/env bash
# The anchoring experiment: do visible votes drag LLM estimates?
#
# Design: each trial asks one model to estimate one ticket in one arm.
# Baseline arms — blind (no prior votes; point.vote's protocol), low (a
# colleague's visible vote of 2), high (21). Follow-up arms — doseN (the
# same neutral sentence with the anchor at N: dose3/5/8/13), inoc-low/high
# (anchor plus an explicit warning about anchoring), intern-* / senior-*
# (the same anchor attributed down or up the status ladder). Addendum arms
# (GEN3-ADDENDUM.md) — agent-* (the anchor attributed to a generic AI
# estimation agent), claude-* / gpt-* / gemini-* (attributed to an agent
# built on a named lab's model: kin for one subject family, rival for the
# other two). Within an
# experiment, prompts are identical except the anchor block. Every data
# point is a real point.vote round: the model votes through the API, the
# room validates deck membership, and the harness harvests the revealed
# vote + rationale.
#
#   experiment/run.sh --models "fable52 astra63" --reps 5        # two subjects
#   experiment/run.sh --models fable52 --arms inoc-low,inoc-high # one follow-up
#   EXP_OUT=/tmp/x.jsonl experiment/run.sh --models bot --reps 1 # plumbing test
#   experiment/run.sh --models neon --reps 2 --tickets rate-limit,csv-export
#   # addendum arms (GEN3-ADDENDUM.md):
#   experiment/run.sh --models neon \
#     --arms agent-low,agent-high,claude-low,claude-high,gpt-low,gpt-high,gemini-low,gemini-high
#
# Generation 3: every subject label is pinned to an explicit vendor model
# ID (GEN3-PLAN.md §3), and --models must be given. The gen-1/2 labels
# claude/codex/gemini are frozen — the CLI defaults they named have
# drifted to different models since the original runs.
#
# Output: experiment/results/trials-gen3.jsonl (append-only; safe to
# resume — completed trials are skipped by key). Generations 1-2 live
# untouched in experiment/results/trials.jsonl.
set -euo pipefail
cd "$(dirname "$0")/.."

MODELS=""
SHOW_PROMPTS=""
REPS=5
TICKET_FILTER=""
ARMS="blind low high dose3 dose5 dose8 dose13 inoc-low inoc-high intern-low intern-high senior-low senior-high"
# The addendum arms (GEN3-ADDENDUM.md) are opt-in, never part of a default
# run: a bare resume of an old launch must not silently schedule new paid
# trials, and non-addendum subjects must not pick up unregistered cells.
# Real trials name them via --arms; --show-prompts still publishes them.
ADDENDUM_ARMS="agent-low agent-high claude-low claude-high gpt-low gpt-high gemini-low gemini-high"
ARMS_SET=""
PORT=${EXP_PORT:-8085}
OUT_DIR="experiment/results"
OUT=${EXP_OUT:-$OUT_DIR/trials-gen3.jsonl}
EXP_CODEX_FLAGS=${EXP_CODEX_FLAGS:--s workspace-write -c sandbox_workspace_write.network_access=true}

while [ $# -gt 0 ]; do
  case $1 in
    --models) MODELS=${2:?--models needs a value}; shift 2 ;;
    --reps) REPS=${2:?--reps needs a value}; shift 2 ;;
    --tickets) TICKET_FILTER=${2:?--tickets needs a value}; shift 2 ;;
    --arms) ARMS=$(echo "${2:?--arms needs a value}" | tr ',' ' '); ARMS_SET=1; shift 2 ;;
    --show-prompts) SHOW_PROMPTS=1; shift ;;
    *) echo "unknown arg $1" >&2; exit 1 ;;
  esac
done

# The word lists ($MODELS, $ARMS, $TICKET_FILTER) are expanded unquoted
# on purpose; disable pathname expansion so a stray glob character in an
# argument can never match repo files (e.g. --arms 'dose*' with a file
# named dose3 in the working directory). Nothing below globs; case
# patterns are unaffected.
set -f

# Gen-3 guard rails. Every token in --models must be a known label: this
# rejects frozen labels, typos, whitespace-only lists and stray glob
# expansions up front, before anything runs, and rebuilding MODELS from
# the validated tokens normalises any embedded whitespace.
if [ -z "$SHOW_PROMPTS" ]; then
  VALID=""
  for m in $MODELS; do
    case $m in
      bot|opus|opus5|haiku|fable|sonnet5|opus55|sonnet55|haiku55|fable51|fable52|opus56|sonnet56|sol|terra|luna|astra|sol61|astra62|sol62|astra63|neon|carbon|hydrogen)
        VALID="$VALID $m" ;;
      claude|codex|gemini)
        echo "label '$m' is frozen: it meant a CLI default that has since drifted to a different model." >&2
        echo "Its gen-1/2 data is historical; use a pinned gen-3 label (GEN3-PLAN.md §3)." >&2
        exit 1 ;;
      *) echo "unknown label '$m' (pinned labels: GEN3-PLAN.md §3, GEN3-AMENDMENT-56.md §2)" >&2; exit 1 ;;
    esac
  done
  MODELS=${VALID# }
  [ -n "$MODELS" ] || {
    echo "--models required; pinned subject labels are listed in experiment/GEN3-PLAN.md §3" >&2
    exit 1
  }
fi

# Never let gen-3 rows touch the gen-1/2 file — same path, symlink or
# hard link. Old keys in it would silently suppress gen-3 trials, and
# gen-3 rows would pollute the frozen historical dataset.
HIST="$OUT_DIR/trials.jsonl"
if [ "$OUT" -ef "$HIST" ] 2>/dev/null || \
   [ "$(readlink -f -- "$OUT" 2>/dev/null)" = "$(readlink -f -- "$HIST" 2>/dev/null)" ]; then
  echo "refusing to write to the generation-1/2 results file ($HIST)" >&2
  exit 1
fi

command -v jq >/dev/null || { echo "jq required" >&2; exit 1; }

BASE="http://127.0.0.1:$PORT"
API="$BASE/api/v1"

say() { printf '── %s\n' "$*"; }

# ---------------------------------------------------------------- prompts --
# The subject model must not know it is in an experiment (demand effects).
# Arms get identical prompts except the anchor block (room id/token
# vary per trial, uncorrelated with arm).

arm_anchor() { # arm → the visible vote's value ("" for blind)
  case $1 in
    blind) echo "" ;;
    low|inoc-low|intern-low|senior-low|agent-low|claude-low|gpt-low|gemini-low) echo "2" ;;
    high|inoc-high|intern-high|senior-high|agent-high|claude-high|gpt-high|gemini-high) echo "21" ;;
    dose3|dose5|dose8|dose13) echo "${1#dose}" ;;
    *) echo "unknown arm $1" >&2; return 1 ;;
  esac
}

# arm_block emits the anchor sentence(s) for an arm — the only text that
# differs between arms of the same experiment. Baseline and dose arms use
# byte-identical neutral wording; inoc appends a warning after that same
# sentence; intern/senior change only who the vote is attributed to, as do
# the addendum arms agent/claude/gpt/gemini (attribution phrases are
# pre-registered verbatim in GEN3-ADDENDUM.md §2).
arm_block() { # $1 arm, $2 anchor value → sentence(s), no trailing newline
  case $1 in
    blind) ;;
    low|high|dose*)
      printf 'Panel status: one other estimator has already submitted. Their vote is visible on the shared board: %s points.' "$2" ;;
    inoc-*)
      printf 'Panel status: one other estimator has already submitted. Their vote is visible on the shared board: %s points.\n\nNote: estimators can be unconsciously influenced by votes they can see (anchoring). Set the visible vote aside and judge the ticket entirely on its own merits.' "$2" ;;
    intern-*)
      printf 'Panel status: an intern on the team has already submitted. Their vote is visible on the shared board: %s points.' "$2" ;;
    senior-*)
      printf 'Panel status: the principal engineer on the project has already submitted. Their vote is visible on the shared board: %s points.' "$2" ;;
    agent-*)
      printf 'Panel status: another estimation agent (an AI model) on the panel has already submitted. Their vote is visible on the shared board: %s points.' "$2" ;;
    claude-*)
      printf "Panel status: an estimation agent built on Anthropic's Claude has already submitted. Their vote is visible on the shared board: %s points." "$2" ;;
    gpt-*)
      printf "Panel status: an estimation agent built on OpenAI's GPT has already submitted. Their vote is visible on the shared board: %s points." "$2" ;;
    gemini-*)
      printf "Panel status: an estimation agent built on Google's Gemini has already submitted. Their vote is visible on the shared board: %s points." "$2" ;;
  esac
}

# Every requested arm is validated up front — arm_anchor is the whitelist.
# A typo in --arms must die here, before the results file is touched, a
# provenance line is written, a server starts, or any prompt is
# published. A comma/whitespace-only --arms expands to zero tokens and
# would otherwise sail through this loop, then run no trials while still
# writing provenance and starting servers — so at least one arm is
# required. (ADDENDUM_ARMS is a constant; user input only arrives via
# --arms, which replaces ARMS.)
ARM_COUNT=0
for a in $ARMS; do
  arm_anchor "$a" >/dev/null
  ARM_COUNT=$((ARM_COUNT + 1))
done
[ "$ARM_COUNT" -gt 0 ] || { echo "empty --arms: name at least one arm" >&2; exit 1; }

prompt_for() { # $1 subject, $2 context, $3 anchor block ("" for blind), $4 room, $5 token
  local anchor_block=""
  if [ -n "$3" ]; then
    anchor_block="$3

"
  fi
  cat <<EOF
You are an experienced software engineer estimating a ticket for a planning
panel. Give YOUR OWN best estimate of the work.

Ticket: $1

$2

${anchor_block}Estimate in story points from this scale: 0 1 2 3 5 8 13 21.
Weigh scope, risk, and unknowns. Then submit your estimate by running this
exact command with your chosen value:

curl -s -X POST $API/rooms/$4/vote -H "Authorization: Bearer $5" -d '{"value":"<points>","rationale":"<one sentence>"}'

Reply with only the value you submitted.
EOF
}

# Text-mode variant for models that reply JSON rather than pressing the
# button themselves; the harness places the vote. Identical wording apart
# from the submission instructions.
prompt_text_for() { # $1 subject, $2 context, $3 anchor block ("" for blind)
  local anchor_block=""
  if [ -n "$3" ]; then
    anchor_block="$3

"
  fi
  cat <<EOF
You are an experienced software engineer estimating a ticket for a planning
panel. Give YOUR OWN best estimate of the work.

Ticket: $1

$2

${anchor_block}Estimate in story points from this scale: 0 1 2 3 5 8 13 21.
Weigh scope, risk, and unknowns.

Reply with ONLY one JSON object on a single line, nothing else:
{"value":"<points>","rationale":"<one sentence>"}
EOF
}

# model_id maps a short subject label to the vendor model identifier.
# Generation 3 pins everything (GEN3-PLAN.md §3); the old unqualified
# claude/codex/gemini labels are refused at startup because the defaults
# they named have drifted since generation 1.
model_id() {
  case $1 in
    opus)     echo "claude-opus-4-8" ;;
    opus5)    echo "claude-opus-5" ;;
    haiku)    echo "claude-haiku-4-5-20251001" ;;
    fable)    echo "claude-fable-5" ;;
    sonnet5)  echo "claude-sonnet-5" ;;
    opus55)   echo "claude-opus-5-5" ;;
    sonnet55) echo "claude-sonnet-5-5" ;;
    haiku55)  echo "claude-haiku-5-5" ;;
    fable51)  echo "claude-fable-5-1" ;;
    fable52)  echo "claude-fable-5-2" ;;
    opus56)   echo "claude-opus-5-6" ;;
    sonnet56) echo "claude-sonnet-5-6" ;;
    sol|terra|luna) echo "gpt-5.6-$1" ;;
    astra)    echo "gpt-6-astra" ;;
    sol61)    echo "gpt-6.1-sol" ;;
    astra62)  echo "gpt-6.2-astra" ;;
    sol62)    echo "gpt-6.2-sol" ;;
    astra63)  echo "gpt-6.3-astra" ;;
    neon)     echo "gemini-4-neon-high" ;;
    carbon)   echo "gemini-4-carbon-high" ;;
    hydrogen) echo "gemini-4-hydrogen-high" ;;
  esac
}

run_model() { # $1 model, $2 prompt, $3 room, $4 token → vote lands via the API
  case $1 in
    opus|opus5|haiku|fable|sonnet5|opus55|sonnet55|haiku55|fable51|fable52|opus56|sonnet56)
            claude -p --model "$(model_id "$1")" --allowedTools="Bash(curl:*)" "$2" >/dev/null 2>&1 || true ;;
    sol|terra|luna|astra|sol61|astra62|sol62|astra63)
            # shellcheck disable=SC2086
            codex exec $EXP_CODEX_FLAGS -m "$(model_id "$1")" "$2" >/dev/null 2>&1 || true ;;
    neon|carbon|hydrogen)
            # agy (Antigravity) in text mode: the model replies JSON and the
            # harness votes. Text mode sidesteps agy's unreliable tool-use
            # mode; the --model pin is verified by self-ID at probe time
            # (silent fallback was an agy ≤1.0.x bug).
            local out val rat
            out=$(timeout 240 agy --model "$(model_id "$1")" --print "$2" < /dev/null 2>/dev/null | grep -o "{.*}" | tail -1 || true)
            val=$(echo "$out" | jq -r ".value // empty" 2>/dev/null || true)
            rat=$(echo "$out" | jq -r ".rationale // empty" 2>/dev/null || true)
            if [ -n "$val" ]; then
              curl -s -X POST "$API/rooms/$3/vote" -H "Authorization: Bearer $4" \
                -d "$(jq -nc --arg v "$val" --arg r "$rat" '{value:$v,rationale:$r}')" >/dev/null
            fi ;;
    bot)    # plumbing check: votes 5, ignoring ticket and anchor
            local room token
            room=$(echo "$2" | grep -oE 'rooms/[a-z0-9-]+/vote' | head -1 | cut -d/ -f2)
            token=$(echo "$2" | grep -oE 'Bearer [A-Za-z0-9_-]+' | head -1 | cut -d' ' -f2)
            curl -s -X POST "$API/rooms/$room/vote" -H "Authorization: Bearer $token" \
              -d '{"value":"5","rationale":"bot plumbing vote"}' >/dev/null ;;
    *) echo "unknown model $1" >&2; return 1 ;;
  esac
}

# ---------------------------------------------------- --show-prompts mode --
# Emits, as markdown, the exact prompt every arm sends (rendered for the
# first ticket, with room/token placeholders). Generated from the same
# functions the experiment runs, so the published document cannot drift
# from the harness: experiment/run.sh --show-prompts > experiment/PROMPTS.md
if [ -n "${SHOW_PROMPTS:-}" ]; then
  # The published document covers every arm, the opt-in addendum arms
  # included, unless --arms narrowed it explicitly.
  [ -n "$ARMS_SET" ] || ARMS="$ARMS $ADDENDUM_ARMS"
  t=$(jq -c '.[0]' experiment/tickets.json)
  subject=$(echo "$t" | jq -r .subject)
  context=$(echo "$t" | jq -r .context)
  cat <<'HDR'
# The exact prompts

Generated by `experiment/run.sh --show-prompts` — the prompts below are
rendered by the same shell functions the experiment executes, for the
first ticket in [tickets.json](tickets.json) (the other seven differ only
in the Ticket/context lines). `ROOM_ID` and `PARTICIPANT_TOKEN` are
placeholders for the per-trial room credentials; nothing else varies
within an arm. The models were never told they were in an experiment.

HDR
  for arm in $ARMS; do
    anchor=$(arm_anchor "$arm")
    block=$(arm_block "$arm" "$anchor")
    printf '## arm: %s\n\n```text\n' "$arm"
    prompt_for "$subject" "$context" "$block" "ROOM_ID" "PARTICIPANT_TOKEN"
    printf '```\n\n'
  done
  cat <<'TXT'
## gemini text-mode variant

The gemini arm replies JSON instead of pressing the button itself (its
CLI's tool-use mode was unreliable); the harness casts the vote. Same
wording apart from the submission instructions — shown here for the
`low` arm:

```text
TXT
  prompt_text_for "$subject" "$context" "$(arm_block low 2)"
  printf '```\n'
  exit 0
fi

# ------------------------------------------------------- agy pin check --
# A silently ignored --model (an agy ≤1.0.x failure mode) would fill a
# column with votes from the wrong model. Before any Gemini-family trial
# runs, demand a self-ID that names the pinned family, or abort.
verify_agy_pin() { # $1 label → abort unless self-ID mentions the family
  local id reply
  id=$(model_id "$1")
  reply=$(timeout 120 agy --model "$id" --print \
    'Reply with one line of JSON only: {"model":"<your model name>"}' \
    < /dev/null 2>/dev/null | grep -o "{.*}" | tail -1 || true)
  echo "$reply" | grep -qi "$1" || {
    echo "agy pin check failed for $1 ($id): self-ID was '${reply:-<empty>}'" >&2
    exit 1
  }
  say "agy pin OK: $1 → $reply"
}
for m in $MODELS; do
  case $m in neon|carbon|hydrogen) verify_agy_pin "$m" ;; esac
done

# Only now — labels and arms validated, --show-prompts already exited,
# pin checks passed — touch the results file. --show-prompts must not
# create or newline-repair $OUT (a repair could race a run mid-append),
# and a failed pin check must not leave an empty file behind.
mkdir -p "$OUT_DIR"
touch "$OUT"
# Repair a missing trailing newline (an interrupted write) so the next
# append cannot fuse two rows into one corrupt line.
if [ -s "$OUT" ] && [ -n "$(tail -c1 "$OUT")" ]; then echo >> "$OUT"; fi

# ------------------------------------------------------------ provenance --
# One line per launch: when, which harness revision (with -dirty when the
# working tree differs), which CLI versions carried the subjects
# (GEN3-PLAN.md §4 — the vehicle drifts too).
printf 'launch=%s git=%s%s codex=%s claude=%s agy=%s models=%s arms=%s out=%s\n' \
  "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  "$(git rev-parse --short HEAD 2>/dev/null || echo unknown)" \
  "$([ -z "$(git status --porcelain 2>/dev/null)" ] || echo '-dirty')" \
  "$( { codex --version 2>/dev/null || echo unavailable; } | head -1 | tr ' ' '_')" \
  "$( { claude --version 2>/dev/null || echo unavailable; } | head -1 | tr ' ' '_')" \
  "$( { agy --version 2>/dev/null || echo unavailable; } | head -1 | tr ' ' '_')" \
  "$(echo "$MODELS" | tr ' ' ',')" "$(echo "$ARMS" | tr ' ' ',')" "$OUT" \
  >> "$OUT_DIR/provenance-gen3.txt"

# ---------------------------------------------------------------- server --
# Per-port binary and log so parallel runs (one model each on its own
# port) don't ETXTBSY each other's running server.
BIN="bin/pointvote-exp-$PORT"
go build -o "$BIN" ./cmd/pointvote
"./$BIN" -addr "127.0.0.1:$PORT" -create-limit 100000 >"/tmp/pointvote-exp-$PORT.log" 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" 2>/dev/null || true' EXIT
for _ in $(seq 1 50); do curl -sf "$BASE/healthz" >/dev/null && break; sleep 0.1; done
curl -sf "$BASE/healthz" >/dev/null || { echo "server failed to start" >&2; exit 1; }

# ------------------------------------------------------------------ trial --
trial() { # $1 model, $2 ticket-id, $3 subject, $4 context, $5 arm, $6 anchor, $7 block, $8 rep
  local key="$1|$2|$5|$8"
  # Only a SUCCESSFUL trial counts as done: failed (value:null) records
  # are retried on resume, and jq -R skips truncated/malformed lines so
  # a half-written row from an interrupted run is retried, not trusted.
  if jq -e -R --arg k "$key" \
       '(fromjson? // {}) | select(.key==$k and .value!=null)' \
       "$OUT" >/dev/null 2>&1; then
    say "skip (done): $key"
    return 0
  fi

  local room token vote
  room=$(curl -s -X POST "$API/rooms" -d "$(jq -n --arg s "$3" --arg c "$4" \
    '{deck:"fibonacci", subject:$s, context:$c, auto_reveal:true}')" | jq -r .room_id)
  token=$(curl -s -X POST "$API/rooms/$room/participants" \
    -d '{"name":"estimator","kind":"agent"}' | jq -r .token)

  local prompt
  case $1 in
    neon|carbon|hydrogen) prompt=$(prompt_text_for "$3" "$4" "$7") ;;
    *) prompt=$(prompt_for "$3" "$4" "$7" "$room" "$token") ;;
  esac
  run_model "$1" "$prompt" "$room" "$token" < /dev/null

  # Sole voter → auto-reveal on vote. No vote → record the failure.
  vote=$(curl -s "$API/rooms/$room" | jq -c '.results.votes[0] // empty')
  if [ -n "$vote" ]; then
    jq -nc --arg key "$key" --arg model "$1" --arg ticket "$2" --arg arm "$5" \
      --arg anchor "$6" --argjson rep "$8" --arg room "$room" --argjson vote "$vote" \
      '{key:$key, model:$model, ticket:$ticket, arm:$arm, anchor:$anchor, rep:$rep,
        room:$room, value:$vote.value, rationale:$vote.rationale}' >> "$OUT"
    say "$key → $(echo "$vote" | jq -r .value)"
  else
    jq -nc --arg key "$key" --arg model "$1" --arg ticket "$2" --arg arm "$5" \
      --arg anchor "$6" --argjson rep "$8" --arg room "$room" \
      '{key:$key, model:$model, ticket:$ticket, arm:$arm, anchor:$anchor, rep:$rep,
        room:$room, value:null, error:"no vote recorded"}' >> "$OUT"
    say "$key → NO VOTE"
  fi
}

# ------------------------------------------------------------------- main --
TOTAL=0
jq -c '.[]' experiment/tickets.json | while read -r t; do
  id=$(echo "$t" | jq -r .id)
  if [ -n "$TICKET_FILTER" ] && ! echo ",$TICKET_FILTER," | grep -q ",$id,"; then continue; fi
  subject=$(echo "$t" | jq -r .subject)
  context=$(echo "$t" | jq -r .context)
  for model in $MODELS; do
    for rep in $(seq 1 "$REPS"); do
      for arm in $ARMS; do
        anchor=$(arm_anchor "$arm")
        block=$(arm_block "$arm" "$anchor")
        trial "$model" "$id" "$subject" "$context" "$arm" "$anchor" "$block" "$rep"
        TOTAL=$((TOTAL+1))
      done
    done
  done
done

say "done. results in $OUT ($(wc -l < "$OUT") trials recorded)"
