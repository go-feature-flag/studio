package model

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	coredto "github.com/thomaspoignant/go-feature-flag/modules/core/dto"
	"github.com/thomaspoignant/go-feature-flag/modules/core/flag"
)

func TestValidateFlagName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "my-flag", false},
		{"empty", "", true},
		{"max length ok", strings.Repeat("a", 200), false},
		{"too long", strings.Repeat("a", 201), true},
		{"multibyte counts characters", strings.Repeat("旗", 200), false},
		{"space", "my flag", true},
		{"whitespace only", "   ", true},
		{"tab", "my\tflag", true},
		{"newline", "my-flag\n", true},
		{"control character", "my\x00flag", true},
		{"accented letters ok", "drapeau-ç", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateFlagName(tt.input)
			assert.Equal(t, tt.wantErr, len(errs) > 0)
		})
	}
}

// flagPayloadCase: field is the expected error field ("" means valid) and msg a
// substring of its message, so each case pins the rule that fired.
type flagPayloadCase struct {
	name  string
	dto   coredto.DTO
	field string
	msg   string
}

// flagPayloadCases is shared by TestValidateFlagPayload and the fuzz seed corpus.
func flagPayloadCases() []flagPayloadCase {
	twoVars := map[string]*any{
		"on":  any3(true),
		"off": any3(false),
	}
	stringVars := map[string]*any{"on": any3("a"), "off": any3("b")}
	defaultRule := &flag.Rule{VariationResult: new("on")}
	progressive := func(initial, end *flag.ProgressiveRolloutStep) coredto.DTO {
		return coredto.DTO{
			Variations:  &twoVars,
			DefaultRule: &flag.Rule{ProgressiveRollout: &flag.ProgressiveRollout{Initial: initial, End: end}},
		}
	}
	scheduled := func(def *flag.Rule, steps ...flag.ScheduledStep) coredto.DTO {
		return coredto.DTO{Variations: &twoVars, DefaultRule: def, Scheduled: &steps}
	}
	step := func(date *time.Time, f flag.InternalFlag) flag.ScheduledStep {
		return flag.ScheduledStep{InternalFlag: f, Date: date}
	}
	longQuery := "b" + strings.Repeat(".b", maxQueryLen/2) + ` eq "x"`
	reduceQuery := `{"==":[{"reduce":[{"var":"arr"},{"cat":[{"var":"accumulator"},{"var":"current"}]},""]},"nomatch"]}`

	return []flagPayloadCase{
		{
			name: "valid minimal",
			dto:  coredto.DTO{Variations: &twoVars, DefaultRule: defaultRule},
		},
		{
			name:  "missing variations",
			dto:   coredto.DTO{DefaultRule: defaultRule},
			field: "payload.variations", msg: "at least 2 variations",
		},
		{
			name:  "missing defaultRule",
			dto:   coredto.DTO{Variations: &twoVars},
			field: "payload.defaultRule", msg: "defaultRule is required",
		},
		{
			name: "rule without query",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Rules: &[]flag.Rule{{VariationResult: new("on")}},
			},
			field: "payload.targeting[0].query", msg: "query is required",
		},
		{
			name: "disabled rule still needs a query",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Rules: &[]flag.Rule{{Disable: new(true), VariationResult: new("on")}},
			},
			field: "payload.targeting[0].query", msg: "query is required",
		},
		{
			name: "defaultRule percentages summing to 100",
			dto: coredto.DTO{
				Variations:  &twoVars,
				DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 50, "off": 50}},
			},
		},
		{
			name: "defaultRule percentages not summing to 100",
			dto: coredto.DTO{
				Variations:  &twoVars,
				DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 50, "off": 30}},
			},
			field: "payload.defaultRule.percentage", msg: "must sum to 100, got 80.00",
		},
		{
			name: "defaultRule relative percentages rejected",
			dto: coredto.DTO{
				Variations:  &twoVars,
				DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 1, "off": 1}},
			},
			field: "payload.defaultRule.percentage", msg: "must sum to 100, got 2.00",
		},
		{
			name: "defaultRule percentages all zero",
			dto: coredto.DTO{
				Variations:  &twoVars,
				DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 0, "off": 0}},
			},
			field: "payload.defaultRule.percentage", msg: "must sum to 100, got 0.00",
		},
		{
			name: "defaultRule percentage out of range names the first share by name",
			dto: coredto.DTO{
				Variations:  &twoVars,
				DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 150, "off": -50}},
			},
			field: "payload.defaultRule.percentage", msg: `percentage for "off" must be between 0 and 100`,
		},
		{
			name: "targeting rule percentages not summing to 100",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Rules: &[]flag.Rule{
					{Query: new(`country eq "FR"`), Percentages: &map[string]float64{"on": 50, "off": 30}},
				},
			},
			field: "payload.targeting[0].percentage", msg: "must sum to 100",
		},
		{
			name: "defaultRule names a missing variation",
			dto: coredto.DTO{
				Variations:  &twoVars,
				DefaultRule: &flag.Rule{VariationResult: new("missing")},
			},
			field: "payload", msg: "invalid variation: missing does not exist",
		},
		{
			name: "targeting percentage names a missing variation",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Rules: &[]flag.Rule{
					{Query: new(`country eq "FR"`), Percentages: &map[string]float64{"on": 50, "missing": 50}},
				},
			},
			field: "payload", msg: "variation missing does not exist",
		},
		{
			name: "variations of mixed types",
			dto: coredto.DTO{
				Variations:  &map[string]*any{"on": any3(true), "off": any3("off")},
				DefaultRule: defaultRule,
			},
			field: "payload", msg: "all variations should have the same type",
		},
		{
			name: "targeting rule with query is valid",
			dto:  withRules(twoVars, defaultRule, `country eq "FR"`),
		},
		{
			name:  "too many targeting rules",
			dto:   withRules(twoVars, defaultRule, slices.Repeat([]string{`country eq "FR"`}, maxTargetingRules+1)...),
			field: "payload.targeting", msg: "at most 100 targeting rules",
		},
		{
			name: "max targeting rules ok",
			dto:  withRules(twoVars, defaultRule, slices.Repeat([]string{`country eq "FR"`}, maxTargetingRules)...),
		},
		{
			name:  "query too long",
			dto:   withRules(twoVars, defaultRule, longQuery),
			field: "payload.targeting[0].query", msg: "query max 4096 characters",
		},
		{
			name: "query length counts characters, not bytes",
			dto:  withRules(twoVars, defaultRule, `plan eq "`+strings.Repeat("é", maxQueryLen-20)+`"`),
		},
		{
			name:  "jsonlogic reduce rejected",
			dto:   withRules(twoVars, defaultRule, reduceQuery),
			field: "payload.targeting[0].query", msg: "jsonlogic reduce is not allowed",
		},
		{
			name: "jsonlogic reduce string value allowed",
			dto:  withRules(twoVars, defaultRule, `{"==":[{"var":"plan"},"reduce"]}`),
		},
		{
			name: "nikunjy reduce word allowed",
			dto:  withRules(twoVars, defaultRule, `plan eq "reduce"`),
		},
		{
			name: "progressive rollout valid",
			dto: progressive(
				&flag.ProgressiveRolloutStep{Variation: new("off"), Percentage: new(0.0), Date: day(1)},
				&flag.ProgressiveRolloutStep{Variation: new("on"), Percentage: new(100.0), Date: day(2)},
			),
		},
		{
			name:  "progressive rollout without end",
			dto:   progressive(&flag.ProgressiveRolloutStep{Variation: new("off"), Date: day(1)}, nil),
			field: "payload.defaultRule.progressiveRollout", msg: "initial and end are required",
		},
		{
			name: "progressive rollout without dates",
			dto: progressive(
				&flag.ProgressiveRolloutStep{Variation: new("off")},
				&flag.ProgressiveRolloutStep{Variation: new("on")},
			),
			field: "payload.defaultRule.progressiveRollout.initial.date", msg: "date is required",
		},
		{
			name: "progressive rollout ending before it starts",
			dto: progressive(
				&flag.ProgressiveRolloutStep{Variation: new("off"), Date: day(2)},
				&flag.ProgressiveRolloutStep{Variation: new("on"), Date: day(1)},
			),
			field: "payload.defaultRule.progressiveRollout.end.date", msg: "end date must be after initial date",
		},
		{
			name: "progressive rollout percentage out of range",
			dto: progressive(
				&flag.ProgressiveRolloutStep{Variation: new("off"), Percentage: new(-50.0), Date: day(1)},
				&flag.ProgressiveRolloutStep{Variation: new("on"), Percentage: new(150.0), Date: day(2)},
			),
			field: "payload.defaultRule.progressiveRollout.initial.percentage", msg: "between 0 and 100",
		},
		{
			name: "experimentation valid",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Experimentation: &coredto.ExperimentationDto{Start: day(1), End: day(2)},
			},
		},
		{
			name: "experimentation ending before it starts",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Experimentation: &coredto.ExperimentationDto{Start: day(2), End: day(1)},
			},
			field: "payload.experimentation.end", msg: "end must be after start",
		},
		{
			name: "scheduled step valid",
			dto:  scheduled(defaultRule, step(day(1), flag.InternalFlag{DefaultRule: &flag.Rule{VariationResult: new("off")}})),
		},
		{
			name:  "scheduled step without date",
			dto:   scheduled(defaultRule, step(nil, flag.InternalFlag{DefaultRule: &flag.Rule{VariationResult: new("off")}})),
			field: "payload.scheduledRollout[0].date", msg: "date is required",
		},
		{
			name: "scheduled step query too long",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Rules: &[]flag.Rule{{Query: new(longQuery), VariationResult: new("on")}},
			})),
			field: "payload.scheduledRollout[0].targeting[0].query", msg: "query max 4096 characters",
		},
		{
			name: "scheduled step jsonlogic reduce rejected",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Rules: &[]flag.Rule{{Query: new(reduceQuery), VariationResult: new("on")}},
			})),
			field: "payload.scheduledRollout[0].targeting[0].query", msg: "jsonlogic reduce is not allowed",
		},
		{
			name: "scheduled step names a missing variation",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Rules: &[]flag.Rule{{Query: new(`country eq "FR"`), VariationResult: new("zzz")}},
			})),
			field: "payload.scheduledRollout[0]", msg: "zzz does not exist",
		},
		{
			name: "scheduled step percentage out of range",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 500}},
			})),
			field: "payload.scheduledRollout[0].defaultRule.percentage", msg: "between 0 and 100",
		},
		{
			name: "scheduled step removes a share with a negative percentage",
			dto: scheduled(
				&flag.Rule{Percentages: &map[string]float64{"on": 50, "off": 50}},
				step(day(1), flag.InternalFlag{
					DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 100, "off": -1}},
				}),
			),
		},
		{
			name: "scheduled step changes the flag type",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Variations: &map[string]*any{"on": any3("yes"), "off": any3("no")},
			})),
			field: "payload.scheduledRollout[0].variations", msg: "from boolean to string",
		},
		{
			name: "scheduled step mixes variation types",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Variations: &map[string]*any{"on": any3("yes")},
			})),
			field: "payload.scheduledRollout[0]", msg: "all variations should have the same type",
		},
		{
			name: "scheduled step disables the flag, starts an experimentation and sets trackEvents and version",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Disable:         new(true),
				TrackEvents:     new(false),
				Version:         new("2"),
				Experimentation: &flag.ExperimentationRollout{Start: day(3), End: day(4)},
			})),
		},
		{
			name: "scheduled step ends the experimentation before it starts",
			dto: coredto.DTO{
				Variations: &twoVars, DefaultRule: defaultRule,
				Experimentation: &coredto.ExperimentationDto{Start: day(5)},
				Scheduled: &[]flag.ScheduledStep{
					step(day(1), flag.InternalFlag{Experimentation: &flag.ExperimentationRollout{End: day(2)}}),
				},
			},
			field: "payload.scheduledRollout[0].experimentation.end", msg: "end must be after start",
		},
		{
			name: "scheduled step uses a variation added by an earlier step",
			dto: coredto.DTO{
				Variations: &stringVars, DefaultRule: defaultRule,
				Scheduled: &[]flag.ScheduledStep{
					step(day(1), flag.InternalFlag{Variations: &map[string]*any{"third": any3("c")}}),
					step(day(2), flag.InternalFlag{DefaultRule: &flag.Rule{VariationResult: new("third")}}),
				},
			},
		},
		{
			name: "scheduled step uses a variation added by a later step",
			dto: coredto.DTO{
				Variations: &stringVars, DefaultRule: defaultRule,
				Scheduled: &[]flag.ScheduledStep{
					step(day(2), flag.InternalFlag{Variations: &map[string]*any{"third": any3("c")}}),
					step(day(1), flag.InternalFlag{DefaultRule: &flag.Rule{VariationResult: new("third")}}),
				},
			},
			field: "payload.scheduledRollout[1]", msg: "third does not exist",
		},
		{
			name: "scheduled step edits a rule added by an earlier step",
			dto: scheduled(defaultRule,
				step(day(1), flag.InternalFlag{Rules: &[]flag.Rule{
					{Name: new("beta"), Query: new(`beta eq true`), VariationResult: new("on")},
				}}),
				step(day(2), flag.InternalFlag{Rules: &[]flag.Rule{{Name: new("beta"), VariationResult: new("off")}}}),
			),
		},
		{
			name: "scheduled step percentages merge into an earlier step's rule",
			dto: scheduled(defaultRule,
				step(day(1), flag.InternalFlag{Rules: &[]flag.Rule{{
					Name: new("beta"), Query: new(`beta eq true`),
					Percentages: &map[string]float64{"on": 50, "off": 50},
				}}}),
				step(day(2), flag.InternalFlag{Rules: &[]flag.Rule{
					{Name: new("beta"), Percentages: &map[string]float64{"on": 80}},
				}}),
			),
			field: "payload.scheduledRollout[1].targeting[0].percentage", msg: "must sum to 100, got 130.00",
		},
		{
			name: "scheduled step edits a rule an earlier step left with an incomplete progressive rollout",
			dto: scheduled(defaultRule,
				step(day(1), flag.InternalFlag{Rules: &[]flag.Rule{{
					Name: new("beta"), Query: new(`beta eq true`), ProgressiveRollout: &flag.ProgressiveRollout{},
				}}}),
				step(day(2), flag.InternalFlag{Rules: &[]flag.Rule{{
					Name:               new("beta"),
					ProgressiveRollout: &flag.ProgressiveRollout{Initial: &flag.ProgressiveRolloutStep{Variation: new("off")}},
				}}}),
			),
			field: "payload.scheduledRollout[1]", msg: "cannot be applied",
		},
		{
			name: "scheduled step merges never leak into another step's validation",
			dto: scheduled(&flag.Rule{VariationResult: new("off")},
				step(day(2), flag.InternalFlag{Rules: &[]flag.Rule{
					{Name: new("beta"), Percentages: &map[string]float64{"off": 50}},
				}}),
				step(day(1), flag.InternalFlag{Rules: &[]flag.Rule{{
					Name: new("beta"), Query: new(`a eq 1`),
					Percentages: &map[string]float64{"on": 50, "off": 60},
				}}}),
			),
			field: "payload.scheduledRollout[1].targeting[0].percentage", msg: "must sum to 100, got 110.00",
		},
		{
			name: "scheduled steps declared out of date order apply by date",
			dto: scheduled(&flag.Rule{Percentages: &map[string]float64{"on": 50, "off": 50}},
				step(day(2), flag.InternalFlag{DefaultRule: &flag.Rule{Percentages: &map[string]float64{"on": 100, "off": -1}}}),
				step(day(1), flag.InternalFlag{DefaultRule: &flag.Rule{Percentages: &map[string]float64{"off": 50}}}),
			),
		},
		{
			name: "scheduled step adds a third boolean variation",
			dto: scheduled(defaultRule, step(day(1), flag.InternalFlag{
				Variations: &map[string]*any{"maybe": any3(true)},
			})),
			field: "payload.scheduledRollout[0].variations", msg: "a boolean flag has at most 2 variations",
		},
		{
			name: "boolean flag with 3 variations",
			dto: coredto.DTO{
				Variations:  &map[string]*any{"on": any3(true), "off": any3(false), "maybe": any3(true)},
				DefaultRule: defaultRule,
			},
			field: "payload.variations", msg: "a boolean flag has at most 2 variations",
		},
		{
			name: "string flag with 3 variations",
			dto: coredto.DTO{
				Variations:  &map[string]*any{"on": any3("a"), "off": any3("b"), "third": any3("c")},
				DefaultRule: defaultRule,
			},
		},
		{
			name:  "top-level disable rejected",
			dto:   coredto.DTO{Variations: &twoVars, DefaultRule: defaultRule, Disable: new(true)},
			field: "payload.disable", msg: "use the flag's disabled state",
		},
	}
}

func TestValidateFlagPayload(t *testing.T) {
	for _, tt := range flagPayloadCases() {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateFlagPayload(tt.dto)
			if tt.field == "" {
				assert.Empty(t, errs)
				return
			}
			assert.True(t, slices.ContainsFunc(errs, func(e ValidationError) bool {
				return e.Field == tt.field && strings.Contains(e.Message, tt.msg)
			}), "want %s: %q, got %+v", tt.field, tt.msg, errs)
		})
	}
}

func FuzzValidateFlagPayload(f *testing.F) {
	for _, tt := range flagPayloadCases() {
		seed, err := json.Marshal(tt.dto)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		dto, err := ParseFlagPayload(raw)
		if err != nil {
			return
		}
		before, err := json.Marshal(dto)
		if err != nil {
			return
		}
		errs := ValidateFlagPayload(dto)
		after, _ := json.Marshal(dto)
		assert.JSONEq(t, string(before), string(after), "ValidateFlagPayload must not mutate its input")
		if len(errs) > 0 {
			return
		}
		reparsed, err := ParseFlagPayload(after)
		if assert.NoError(t, err, "a valid payload must round-trip") {
			assert.Empty(t, ValidateFlagPayload(reparsed), "a valid payload must stay valid once round-tripped")
		}
	})
}

func TestFlagAt(t *testing.T) {
	// Two steps editing the same rule, so a merge that aliases the input's step
	// rules shows up as a mutated input.
	authored := func() flag.InternalFlag {
		return flag.InternalFlag{
			Variations:  &map[string]*any{"on": any3(true), "off": any3(false)},
			DefaultRule: &flag.Rule{VariationResult: new("on")},
			TrackEvents: new(true),
			Version:     new("1"),
			Scheduled: &[]flag.ScheduledStep{
				{Date: day(3), InternalFlag: flag.InternalFlag{
					TrackEvents: new(false), Version: new("2"),
					Rules: &[]flag.Rule{{Name: new("beta"), Percentages: &map[string]float64{"off": 50}}},
				}},
				{Date: day(2), InternalFlag: flag.InternalFlag{Rules: &[]flag.Rule{{
					Name: new("beta"), Query: new(`a eq 1`), Percentages: &map[string]float64{"on": 50, "off": 60},
				}}}},
			},
		}
	}
	tests := []struct {
		name            string
		date            *time.Time
		wantTrackEvents bool
		wantVersion     string
		wantPercentages map[string]float64
	}{
		{name: "before any step", date: day(1), wantTrackEvents: true, wantVersion: "1"},
		{
			name: "step not yet due", date: day(2), wantTrackEvents: true, wantVersion: "1",
			wantPercentages: map[string]float64{"on": 50, "off": 60},
		},
		{
			name: "due steps apply by date", date: day(3), wantTrackEvents: false, wantVersion: "2",
			wantPercentages: map[string]float64{"on": 50, "off": 50},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := authored()
			at, err := flagAt(f, *tt.date)
			assert.NoError(t, err)
			assert.Equal(t, tt.wantTrackEvents, at.IsTrackEvents())
			assert.Equal(t, tt.wantVersion, at.GetVersion())
			if tt.wantPercentages == nil {
				assert.Empty(t, at.GetRules())
			} else if assert.Len(t, at.GetRules(), 1) {
				assert.Equal(t, tt.wantPercentages, at.GetRules()[0].GetPercentages())
			}
			assert.Equal(t, authored(), f, "flagAt must not mutate its input")
		})
	}
}

func any3(v any) *any { return &v }

func day(d int) *time.Time {
	t := time.Date(2030, time.January, d, 0, 0, 0, 0, time.UTC)
	return &t
}

func withRules(vars map[string]*any, def *flag.Rule, queries ...string) coredto.DTO {
	rules := make([]flag.Rule, len(queries))
	for i, q := range queries {
		rules[i] = flag.Rule{Query: new(q), VariationResult: new("on")}
	}
	return coredto.DTO{Variations: &vars, DefaultRule: def, Rules: &rules}
}

// InferFlagTypeCases is exported (test-only) so flag_type_db_test.go can run
// them through the flag_versions.flag_type column, which mirrors InferFlagType.
// OpenFeature is what OpenFeatureFlagType maps the inferred type to.
var InferFlagTypeCases = []struct {
	Name, Payload, Want, OpenFeature string
}{
	{"boolean", `{"variations":{"on":true,"off":false}}`, "boolean", "boolean"},
	{"string", `{"variations":{"a":"x","b":"y"}}`, "string", "string"},
	{"int", `{"variations":{"a":1,"b":2}}`, "int", "integer"},
	{"float", `{"variations":{"a":1.5,"b":2.5}}`, "float", "float"},
	{"mixed int/float is float", `{"variations":{"a":1,"b":2.5}}`, "float", "float"},
	{"mixed float/int is float", `{"variations":{"a":2.5,"b":1}}`, "float", "float"},
	{"mixed types are unknown", `{"variations":{"on":true,"off":"off"}}`, "unknown", ""},
	{"json object", `{"variations":{"a":{"k":"v"},"b":{"k":"w"}}}`, "json", "object"},
	{"json array", `{"variations":{"a":[1,2],"b":[3]}}`, "json", "object"},
	// Lax jsonpath once typed a one-string array as a string.
	{"json array of one string", `{"variations":{"a":["a"],"b":["b"]}}`, "json", "object"},
	{"no variations", `{"defaultRule":{}}`, "unknown", ""},
	{"empty payload", ``, "unknown", ""},
	{"invalid json", `not-json`, "unknown", ""},
}

func TestInferFlagType(t *testing.T) {
	for _, tt := range InferFlagTypeCases {
		t.Run(tt.Name, func(t *testing.T) {
			assert.Equal(t, tt.Want, InferFlagType(json.RawMessage(tt.Payload)))
			assert.Equal(t, tt.OpenFeature, OpenFeatureFlagType(json.RawMessage(tt.Payload)))
		})
	}
}

func TestFlagSummaryFromPayload(t *testing.T) {
	tests := []struct {
		name      string
		payload   string
		wantVars  []string
		wantDist  map[string]float64
		wantRules int
		wantProg  *ProgressiveSummary
	}{
		{
			name:     "single-variation default serves 100%",
			payload:  `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}`,
			wantVars: []string{"on", "off"},
			wantDist: map[string]float64{"on": 100},
		},
		{
			name:     "percentage default keeps the split and drops zero weights",
			payload:  `{"variations":{"a":"x","b":"y","c":"z"},"defaultRule":{"percentage":{"a":60,"b":40,"c":0}}}`,
			wantVars: []string{"a", "b", "c"},
			wantDist: map[string]float64{"a": 60, "b": 40},
		},
		{
			name: "targeting rules are counted",
			payload: `{"variations":{"a":"x","b":"y"},"targeting":[{"query":"a eq 1","variation":"a"},` +
				`{"query":"b eq 2","variation":"b"}],"defaultRule":{"variation":"a"}}`,
			wantVars:  []string{"a", "b"},
			wantDist:  map[string]float64{"a": 100},
			wantRules: 2,
		},
		{
			name:     "variation order follows payload document order",
			payload:  `{"variations":{"zebra":"z","alpha":"a","mid":"m"}}`,
			wantVars: []string{"zebra", "alpha", "mid"},
		},
		{
			name: "progressive-rollout default has no split but reports initial→end",
			payload: `{"variations":{"a":"x","b":"y"},"defaultRule":{"progressiveRollout":` +
				`{"initial":{"variation":"a","percentage":0},"end":{"variation":"b","percentage":100}}}}`,
			wantVars: []string{"a", "b"},
			wantProg: &ProgressiveSummary{InitialVariation: "a", EndVariation: "b", From: 0, To: 100},
		},
		{
			name: "progressive-rollout default defaults missing percentages to 0/100",
			payload: `{"variations":{"a":"x","b":"y"},"defaultRule":{"progressiveRollout":` +
				`{"initial":{"variation":"a"},"end":{"variation":"b"}}}}`,
			wantVars: []string{"a", "b"},
			wantProg: &ProgressiveSummary{InitialVariation: "a", EndVariation: "b", From: 0, To: 100},
		},
		{
			name: "progressive-rollout default with a missing step uses its default",
			payload: `{"variations":{"a":"x","b":"y"},"defaultRule":{"progressiveRollout":` +
				`{"initial":{"variation":"a","percentage":10}}}}`,
			wantVars: []string{"a", "b"},
			wantProg: &ProgressiveSummary{InitialVariation: "a", From: 10, To: 100},
		},
		{name: "empty payload yields zero values", payload: ``},
		{name: "invalid payload yields zero values", payload: `not-json`},
		{name: "empty object yields zero values", payload: `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vars, dist, rules, prog := FlagSummaryFromPayload(json.RawMessage(tt.payload))
			assert.Equal(t, tt.wantVars, vars)
			assert.Equal(t, tt.wantDist, dist)
			assert.Equal(t, tt.wantRules, rules)
			assert.Equal(t, tt.wantProg, prog)
		})
	}
}

func TestParseFlagPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    coredto.DTO
		wantErr bool
	}{
		{
			name:    "valid",
			payload: `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}`,
			want: coredto.DTO{
				Variations:  &map[string]*any{"on": any3(true), "off": any3(false)},
				DefaultRule: &flag.Rule{VariationResult: new("on")},
			},
		},
		{
			name:    "metadata keys are free-form",
			payload: `{"variations":{"on":true},"metadata":{"anything":{"goes":1}}}`,
			want: coredto.DTO{
				Variations: &map[string]*any{"on": any3(true)},
				Metadata:   &map[string]any{"anything": map[string]any{"goes": float64(1)}},
			},
		},
		{name: "not json", payload: `not json`, wantErr: true},
		{name: "unknown top-level field", payload: `{"rules":[]}`, wantErr: true},
		{name: "unknown rule field", payload: `{"targeting":[{"query":"a eq 1","varation":"on"}]}`, wantErr: true},
		{name: "unknown default rule field", payload: `{"defaultRule":{"variaton":"on"}}`, wantErr: true},
		{
			name:    "unknown scheduled step field",
			payload: `{"scheduledRollout":[{"date":"2030-01-01T00:00:00Z","dfaultRule":{}}]}`,
			wantErr: true,
		},
		{name: "trailing data", payload: `{"variations":{"on":true}}{}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto, err := ParseFlagPayload(json.RawMessage(tt.payload))
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.want, dto)
		})
	}
}

func TestUsesJSONLogicReduce(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  bool
	}{
		{"top-level reduce", `{"reduce":[{"var":"a"},{"+":[1,2]},0]}`, true},
		{"nested reduce", `{"and":[{"==":[1,1]},{"reduce":[[],{},0]}]}`, true},
		{"reduce as a string value is not a match", `{"==":[{"var":"op"},"reduce"]}`, false},
		{"no reduce", `{"==":[{"var":"a"},1]}`, false},
		{"unparseable", `{"reduce":`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, usesJSONLogicReduce(tt.query))
		})
	}
}

func TestSetFlagTypeMetadata(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "adds metadata block when absent",
			in:   `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}`,
			want: `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},"metadata":{"flagType":"boolean"}}`,
		},
		{
			name: "int maps to integer",
			in:   `{"variations":{"a":1,"b":2}}`,
			want: `{"variations":{"a":1,"b":2},"metadata":{"flagType":"integer"}}`,
		},
		{
			// flagType is appended after the existing keys, which keep their order.
			name: "preserves existing metadata keys and their order",
			in:   `{"variations":{"a":"x","b":"y"},"metadata":{"owner":"team-a","description":"d"}}`,
			want: `{"variations":{"a":"x","b":"y"},"metadata":{"owner":"team-a","description":"d","flagType":"string"}}`,
		},
		{
			// flagType keeps its original position; only the value changes.
			name: "overwrites a stale flagType authoritatively",
			in:   `{"variations":{"on":true,"off":false},"metadata":{"flagType":"string","owner":"team-a"}}`,
			want: `{"variations":{"on":true,"off":false},"metadata":{"flagType":"boolean","owner":"team-a"}}`,
		},
		{
			name: "unknown type is a no-op",
			in:   `{"defaultRule":{"variation":"on"}}`,
			want: `{"defaultRule":{"variation":"on"}}`,
		},
		{
			name: "null metadata is replaced with an object",
			in:   `{"variations":{"a":"x","b":"y"},"metadata":null}`,
			want: `{"variations":{"a":"x","b":"y"},"metadata":{"flagType":"string"}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := SetFlagTypeMetadata(json.RawMessage(tt.in))
			assert.NoError(t, err)
			assert.Equal(t, tt.want, string(out))

			again, err := SetFlagTypeMetadata(out)
			assert.NoError(t, err)
			assert.Equal(t, string(out), string(again), "must be idempotent")
		})
	}
}

func TestParseOrderedObject(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantKeys   []string
		wantValues []string
		wantErr    bool
	}{
		{name: "preserves key order", input: `{"b":1,"a":2,"c":3}`,
			wantKeys: []string{"b", "a", "c"}, wantValues: []string{"1", "2", "3"}},
		{name: "single key", input: `{"a":1}`, wantKeys: []string{"a"}, wantValues: []string{"1"}},
		{name: "empty input", input: ``, wantErr: true},
		{name: "not an object", input: `[1,2,3]`, wantErr: true},
		{name: "scalar", input: `42`, wantErr: true},
		{name: "malformed value", input: `{"a":}`, wantErr: true},
		{name: "truncated", input: `{"a":1`, wantErr: true},
		{name: "trailing comma", input: `{"a":1,}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			obj, err := parseOrderedObject([]byte(tt.input))
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, tt.wantKeys, obj.keys)
			for i, k := range tt.wantKeys {
				v, ok := obj.get(k)
				assert.True(t, ok, k)
				assert.Equal(t, json.RawMessage(tt.wantValues[i]), v)
			}
			_, ok := obj.get("missing")
			assert.False(t, ok)

			out, err := json.Marshal(obj)
			assert.NoError(t, err)
			assert.Equal(t, tt.input, string(out), "round trip keeps key order")
		})
	}
}

func TestValidateFlagTypeUnchanged(t *testing.T) {
	boolP := `{"variations":{"on":true,"off":false}}`
	stringP := `{"variations":{"a":"x","b":"y"}}`
	intP := `{"variations":{"a":1,"b":2}}`
	floatP := `{"variations":{"a":1.5,"b":2.5}}`

	tests := []struct {
		name     string
		current  string
		next     string
		wantErrs int
	}{
		{"same boolean type", boolP, boolP, 0},
		{"boolean to string", boolP, stringP, 1},
		{"int to float", intP, floatP, 1},
		{"unknown current is skipped", ``, stringP, 0},
		{"unknown next is skipped", boolP, ``, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateFlagTypeUnchanged(
				json.RawMessage(tt.current),
				json.RawMessage(tt.next),
			)
			assert.Len(t, errs, tt.wantErrs)
			if tt.wantErrs > 0 {
				assert.Equal(t, "payload.variations", errs[0].Field)
			}
		})
	}
}

func TestFlagTagsFromPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    []string
	}{
		{"absent metadata", `{"variations":{"on":true,"off":false}}`, nil},
		{"absent tags", `{"metadata":{"owner":"me"}}`, nil},
		{"empty array", `{"metadata":{"tags":[]}}`, nil},
		{"non-array", `{"metadata":{"tags":"nope"}}`, nil},
		{"simple", `{"metadata":{"tags":["beta","prod"]}}`, []string{"beta", "prod"}},
		{"trim + drop empty + skip non-string", `{"metadata":{"tags":["  beta  ","",42,"prod"]}}`, []string{"beta", "prod"}},
		{"case-insensitive dedupe keeps first casing", `{"metadata":{"tags":["Prod","prod"," PROD "]}}`, []string{"Prod"}},
		{"empty payload", ``, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FlagTagsFromPayload(json.RawMessage(tt.payload)))
		})
	}
}

func TestNormalizeFlagTags(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
	}{
		{
			// tags collapse to ["Prod","beta"]; key order (owner, tags,
			// description) and other metadata are preserved.
			name: "rewrites tags to a canonical set",
			payload: `{"variations":{"on":true,"off":false},` +
				`"metadata":{"owner":"me","tags":["Prod","prod","  beta  ",""],"description":"d"}}`,
			want: `{"variations":{"on":true,"off":false},"metadata":{"owner":"me","tags":["Prod","beta"],"description":"d"}}`,
		},
		{
			name:    "empty result drops the tags key",
			payload: `{"metadata":{"owner":"me","tags":["   ",""]}}`,
			want:    `{"metadata":{"owner":"me"}}`,
		},
		{name: "absent tags unchanged", payload: `{"metadata":{"owner":"me"}}`, want: `{"metadata":{"owner":"me"}}`},
		{name: "absent metadata unchanged", payload: `{"variations":{}}`, want: `{"variations":{}}`},
		{name: "malformed payload unchanged", payload: `not json`, want: `not json`},
		{name: "empty payload unchanged", payload: ``, want: ``},
		{name: "non-object metadata unchanged", payload: `{"metadata":"x"}`, want: `{"metadata":"x"}`},
		{name: "non-array tags unchanged", payload: `{"metadata":{"tags":"x"}}`, want: `{"metadata":{"tags":"x"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := NormalizeFlagTags(json.RawMessage(tt.payload))
			assert.NoError(t, err)
			assert.Equal(t, tt.want, string(out))
		})
	}
}

func TestValidatePayloadText(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{"empty payload", ``, false},
		{"no NUL", `{"variations":{"on":true},"metadata":{"description":"a\u0001b"}}`, false},
		{"escaped backslash before u0000", `{"metadata":{"description":"a\\u0000b"}}`, false},
		{"NUL in a string", `{"metadata":{"description":"a\u0000b"}}`, true},
		{"NUL in a key", `{"variations":{"o\u0000n":true}}`, true},
		{"malformed payload left to ParseFlagPayload", `{"a":`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidatePayloadText(json.RawMessage(tt.payload))
			if !tt.wantErr {
				assert.Empty(t, errs)
				return
			}
			assert.Equal(t, ValidationErrors{{Field: "payload", Message: `payload must not contain \u0000 (NUL) in any key or string`}}, errs)
		})
	}
}

// Payloads are user input: the check never panics, and only a \u0000 escape
// in the text can trip it.
func FuzzValidatePayloadText(f *testing.F) {
	for _, s := range []string{``, `{"metadata":{"description":"a\u0000b"}}`, `{"variations":{"o\u0000n":true}}`,
		`{"metadata":{"description":"a\\u0000b"}}`, `{"a":`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, payload string) {
		errs := ValidatePayloadText(json.RawMessage(payload))
		if !strings.Contains(payload, `\u0000`) {
			assert.Empty(t, errs)
		}
	})
}

func TestValidateFlagTags(t *testing.T) {
	mkTags := func(n int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = `"t` + strings.Repeat("x", 0) + string(rune('a'+i%26)) + `"`
		}
		return `{"metadata":{"tags":[` + strings.Join(parts, ",") + `]}}`
	}
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{"empty payload", ``, false},
		{"no tags", `{"metadata":{"owner":"me"}}`, false},
		{"non-string tag", `{"metadata":{"tags":[1]}}`, true},
		{"valid", `{"metadata":{"tags":["beta","prod"]}}`, false},
		// D4:A: a non-array legacy scalar `tags` is left untouched, not rejected,
		// so a flag carrying it stays editable.
		{"non-array legacy scalar ok", `{"metadata":{"tags":"x"}}`, false},
		{"empty tag after trim", `{"metadata":{"tags":["  "]}}`, true},
		{"comma in tag", `{"metadata":{"tags":["a,b"]}}`, true},
		{"too long", `{"metadata":{"tags":["` + strings.Repeat("x", 51) + `"]}}`, true},
		{"exactly 50 chars ok", `{"metadata":{"tags":["` + strings.Repeat("x", 50) + `"]}}`, false},
		{"too many", mkTags(51), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := ValidateFlagTags(json.RawMessage(tt.payload))
			assert.Equal(t, tt.wantErr, len(errs) > 0, "errors: %+v", errs)
		})
	}
}
