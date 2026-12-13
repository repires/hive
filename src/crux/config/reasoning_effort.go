package config

import "strings"

// AgyDefaultEffort is the reasoning effort passed alongside agy's --model
// when the agent has no usable reasoning_effort configured and the model id
// does not already encode an effort (see AgyEffortFlag). "low" is the effort
// agy defaults to on its own, so this makes the configured model take
// effect without changing behaviour.
const AgyDefaultEffort = "low"

// agySuffixEfforts lists agy efforts a model id can encode as a trailing
// "-<effort>" suffix, longest first so "-xhigh" wins over any shorter match.
var agySuffixEfforts = []string{"medium", "xhigh", "high", "low", "max"}

// AgyEffortSuffix returns the effort encoded in agy's model id suffix
// ("-low", "-medium", "-high", "-xhigh", "-max"), or "" when the id carries
// none. agy 1.5.30 rejects --effort together with a suffixed model id — the
// suffix IS the effort — so launchers must not pass the flag for these.
func AgyEffortSuffix(model string) string {
	for _, v := range agySuffixEfforts {
		if strings.HasSuffix(model, "-"+v) {
			return v
		}
	}
	return ""
}

// AgyIsOrchestrator reports whether model is an agy Orchestrator model
// (gemini-pro-orchestrator-*). These run at a fixed effort with no suffix
// and are not adjustable: agy 1.5.30 rejects --effort with them outright.
func AgyIsOrchestrator(model string) bool {
	return strings.Contains(model, "orchestrator")
}

// AgyEffortFlag returns the --effort value to launch agy with, or "" when
// no --effort flag must be sent at all: Orchestrator models run at a fixed
// effort, and suffixed model ids already encode theirs. For a bare model id
// the configured effort is used when agy accepts it, else AgyDefaultEffort.
// Agy 1.5.30 rejects a mismatched --effort on suffixed/Orchestrator models,
// and an unknown effort token makes it ignore --model entirely.
func AgyEffortFlag(model, effort string) string {
	if AgyIsOrchestrator(model) || AgyEffortSuffix(model) != "" {
		return ""
	}
	if ValidEffort("agy", effort) {
		return effort
	}
	return AgyDefaultEffort
}

// AgyLaunchEffort returns the effort agy actually runs at for model/effort:
// the suffix effort for suffixed ids, "" for Orchestrator models (fixed,
// unresolvable here), else the --effort flag value. Used for attribution
// (ResolveReasoningEffort), where the suffix counts even though no flag is
// sent.
func AgyLaunchEffort(model, effort string) string {
	if s := AgyEffortSuffix(model); s != "" {
		return s
	}
	return AgyEffortFlag(model, effort)
}

// ResolveReasoningEffort reports the reasoning effort the runtime actually
// launches a given backend/model pair with, given the agent's configured
// reasoning_effort. The attribution trail is resolved in TWO places —
// Manager.InvocationMetadata for a running agent, and cmd/hive's fallback
// that reads straight from config when the runtime does not know the agent —
// and both must give the same answer. It is pure, so it lives in the
// configuration leaf rather than behind the runtime seam
// (hivecommons/hive#14138, stage 1).
//
// Before this existed the fallback carried its own hardcoded "low", so
// changing AgyDefaultEffort would have left cmd/hive silently stamping PRs
// with an effort agy was no longer being launched with. An attribution trail
// that misreports is worse than one that says nothing.
//
// The rules mirror the launch path exactly:
//   - agy REQUIRES --effort whenever --model is given, so with a model it runs
//     at AgyLaunchEffort(model, configured) and with no model at no effort at all.
//   - codex is launched with `-c model_reasoning_effort` only when an effort
//     is configured; unset means codex's own default, which the hive does not
//     resolve, so the honest answer is the configured value verbatim.
//   - claude is launched with `--effort` only when the configured effort is
//     one Claude Code accepts (the launch path drops anything else), so the
//     answer is the configured value when valid and "" otherwise — never a
//     value the CLI was not actually given (hivecommons/hive#8377).
//   - omp is launched with `--thinking` only when an effort is configured;
//     unset means omp's per-model default, so report the configured value.
//   - litellm sends a configured effort as `reasoning_effort` on every
//     gateway request (hivecommons/hive#21416); unset leaves the gateway's
//     default, so report the configured value.
//   - copilot is launched with `--reasoning-effort` only for a concrete
//     model and a level the CLI parses (CopilotLaunchEffort); Auto and
//     unset mean the model's own default, which the hive does not resolve,
//     so the answer is "" (hivecommons/hive#23087).
//   - every other backend takes its effort from its own config, which the
//     hive does not resolve here, so the honest answer is "".
func ResolveReasoningEffort(backend, model, configured string) string {
	switch backend {
	case "agy":
		if model != "" {
			return AgyLaunchEffort(model, configured)
		}
		return ""
	case "codex", "omp", GatewayKindLiteLLM:
		return configured
	case CopilotBackend:
		return CopilotLaunchEffort(model, configured)
	case ClaudeBackend:
		if ValidEffort(ClaudeBackend, configured) {
			return configured
		}
		return ""
	}
	return ""
}

// CopilotAutoModel is the Copilot CLI's auto-selection sentinel, shown to
// operators as "Copilot Fusion (Auto)". Copilot picks the concrete model per
// task, so a per-model reasoning effort has nothing to attach to: the Fusion
// tier and the Auto routing profile are separate Copilot settings, never a
// reasoning effort (hivecommons/hive#23087).
const CopilotAutoModel = "auto"

// CopilotReasoningEffortLevels is every value the pinned Copilot CLI's
// `--reasoning-effort <level>` flag parses. It is a ceiling, not a menu:
// which levels a given model offers comes from the SDK catalog
// (supportedReasoningEfforts), and only those are offered and accepted at
// set time. The launch path uses this list to drop a value the CLI could
// not parse at all rather than break the agent's launch.
var CopilotReasoningEffortLevels = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

// CopilotLaunchEffort returns the `--reasoning-effort` value a copilot agent
// is launched with: the configured effort when the model is a concrete
// Copilot model and the value is one the CLI parses, else "" (the model's
// own default). Auto never carries an effort — the per-model level would
// silently apply to whichever model Fusion routed to.
func CopilotLaunchEffort(model, configured string) string {
	if configured == "" || model == "" || strings.EqualFold(model, CopilotAutoModel) {
		return ""
	}
	for _, v := range CopilotReasoningEffortLevels {
		if v == configured {
			return configured
		}
	}
	return ""
}
