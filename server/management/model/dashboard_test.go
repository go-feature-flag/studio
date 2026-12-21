package model

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBuildTeamDashboard(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	old := now.Add(-StaleAfter)
	recent := now.Add(-StaleAfter + time.Hour)
	const (
		single    = `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}`
		allOff    = `{"variations":{"on":true,"off":false},"defaultRule":{"percentage":{"on":0,"off":100}}}`
		split     = `{"variations":{"on":true,"off":false},"defaultRule":{"percentage":{"on":50,"off":50}}}`
		targeted  = `{"variations":{"on":true,"off":false},"targeting":[{"query":"beta eq true","variation":"on"}],"defaultRule":{"variation":"off"}}`
		scheduled = `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},` +
			`"scheduledRollout":[{"date":"2026-07-01T00:00:00Z","defaultRule":{"variation":"off"}}]}`
		experiment = `{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},` +
			`"experimentation":{"start":"2026-01-01T00:00:00Z","end":"2026-12-01T00:00:00Z"}}`
		rollout = `{"variations":{"on":true,"off":false},"defaultRule":{"progressiveRollout":{` +
			`"initial":{"variation":"off","date":"2026-05-01T00:00:00Z"},` +
			`"end":{"variation":"on","percentage":80,"date":"2026-07-01T00:00:00Z"}}}}`
	)
	row := func(id, payload string, changedAt time.Time) DashboardFlagRow {
		return DashboardFlagRow{ID: id, FlagsetID: "fs", Name: id, Payload: json.RawMessage(payload), DistributionChangedAt: changedAt}
	}
	staleSince := func(r DashboardFlagRow, variation string, since time.Time) StaleFlag {
		return StaleFlag{ID: r.ID, FlagsetID: "fs", Name: r.Name, Variation: variation, ServedSince: since}
	}
	stale := func(r DashboardFlagRow, variation string) StaleFlag {
		return staleSince(r, variation, r.DistributionChangedAt)
	}
	// Payloads of the cases checked against GO Feature Flag core's evaluation.
	longAgo := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	april := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	const (
		bool2       = `"variations":{"on":true,"off":false}`
		stepRollout = `{` + bool2 + `,"defaultRule":{"variation":"on"},"scheduledRollout":[{"date":"2026-05-01T00:00:00Z",` +
			`"defaultRule":{"progressiveRollout":{"initial":{"variation":"off","date":"2026-05-01T00:00:00Z"},` +
			`"end":{"variation":"on","date":"2026-07-01T00:00:00Z"}}}}]}`
		tinySplit     = `{"variations":{"a":"x","z":"y"},"defaultRule":{"percentage":{"a":100,"z":0.001}}}`
		customBucket  = `{` + bool2 + `,"bucketingKey":"company.id","defaultRule":{"variation":"on"}}`
		emptyBucket   = `{` + bool2 + `,"bucketingKey":"","defaultRule":{"variation":"on"}}`
		emptyName     = `{"variations":{"":true,"off":false},"defaultRule":{"variation":""}}`
		unknownName   = `{` + bool2 + `,"defaultRule":{"variation":"missing"}}`
		disabledRule  = `{` + bool2 + `,"targeting":[{"query":"beta eq true","variation":"on","disable":true}],"defaultRule":{"variation":"off"}}`
		emptySchedule = `{` + bool2 + `,"defaultRule":{"variation":"on"},"scheduledRollout":[]}`
		endedRollout  = `{` + bool2 + `,"defaultRule":{"progressiveRollout":{"initial":{"variation":"off","date":"2026-03-01T00:00:00Z"},` +
			`"end":{"variation":"on","date":"2026-04-01T00:00:00Z"}}}}`
		endedAtZero = `{` + bool2 + `,"defaultRule":{"progressiveRollout":{"initial":{"variation":"off","date":"2026-03-01T00:00:00Z"},` +
			`"end":{"variation":"on","percentage":0,"date":"2026-04-01T00:00:00Z"}}}}`
		endedAt80 = `{` + bool2 + `,"defaultRule":{"progressiveRollout":{"initial":{"variation":"off","date":"2026-03-01T00:00:00Z"},` +
			`"end":{"variation":"on","percentage":80,"date":"2026-04-01T00:00:00Z"}}}}`
		endedRecently = `{` + bool2 + `,"defaultRule":{"progressiveRollout":{"initial":{"variation":"off","date":"2026-05-01T00:00:00Z"},` +
			`"end":{"variation":"on","date":"2026-05-22T00:00:00Z"}}}}`
		stepRecent = `{` + bool2 + `,"defaultRule":{"variation":"on"},` +
			`"scheduledRollout":[{"date":"2026-05-22T00:00:00Z","defaultRule":{"variation":"off"}}]}`
		stepApril = `{` + bool2 + `,"defaultRule":{"variation":"on"},` +
			`"scheduledRollout":[{"date":"2026-04-01T00:00:00Z","defaultRule":{"variation":"off"}}]}`
		stepDisables         = `{` + bool2 + `,"defaultRule":{"variation":"on"},"scheduledRollout":[{"date":"2026-04-01T00:00:00Z","disable":true}]}`
		stepEnables          = `{` + bool2 + `,"defaultRule":{"variation":"on"},"scheduledRollout":[{"date":"2026-04-01T00:00:00Z","disable":false}]}`
		rolloutEnabledByStep = `{` + bool2 + `,"defaultRule":{"progressiveRollout":{` +
			`"initial":{"variation":"off","date":"2026-05-01T00:00:00Z"},"end":{"variation":"on","date":"2026-07-01T00:00:00Z"}}},` +
			`"scheduledRollout":[{"date":"%s","disable":false}]}`
		nearlyAll          = `{"variations":{"a":"x","z":"y"},"defaultRule":{"percentage":{"a":99.9995,"z":0.0005}}}`
		endedSameVariation = `{` + bool2 + `,"defaultRule":{"progressiveRollout":{"initial":{"variation":"on","date":"2026-03-01T00:00:00Z"},` +
			`"end":{"variation":"on","percentage":80,"date":"2026-04-01T00:00:00Z"}}}}`
	)
	disabled := row("disabled", single, old)
	disabled.Disabled = true
	unownedStale := row("unowned-stale", single, old)
	unownedStale.Unowned = true
	noVersion := DashboardFlagRow{ID: "no-version", Name: "no-version", Unowned: true, DistributionChangedAt: old}
	disabledRollout := row("rollout", rollout, recent)
	disabledRollout.Disabled = true
	date := func(s string) *time.Time { d, _ := time.Parse(time.RFC3339, s); return &d }
	str := func(s string) *string { return &s }
	pct := func(f float64) *float64 { return &f }
	disabledRow := func(id, payload string) DashboardFlagRow {
		r := row(id, payload, longAgo)
		r.Disabled = true
		return r
	}
	enabledByStep := disabledRow("a", stepEnables)
	steps := func(disabled bool) DashboardRollout {
		return DashboardRollout{
			ID: "a", FlagsetID: "fs", Name: "a", Disabled: disabled,
			Initial: &RolloutStep{Variation: str("off"), Date: date("2026-05-01T00:00:00Z")},
			End:     &RolloutStep{Variation: str("on"), Date: date("2026-07-01T00:00:00Z")},
		}
	}

	tests := []struct {
		name  string
		rows  []DashboardFlagRow
		limit int
		want  TeamDashboard
	}{
		{
			name:  "single variation unchanged for 30 days is stale",
			rows:  []DashboardFlagRow{row("a", single, old)},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{stale(row("a", single, old), "on")}, AttentionCount: 1},
		},
		{
			name:  "a 100% percentage wins over the others at 0%",
			rows:  []DashboardFlagRow{row("a", allOff, old)},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{stale(row("a", allOff, old), "off")}, AttentionCount: 1},
		},
		{name: "changed less than 30 days ago", rows: []DashboardFlagRow{row("a", single, recent)}, limit: 5},
		{name: "disabled", rows: []DashboardFlagRow{disabled}, limit: 5},
		{name: "percentage split", rows: []DashboardFlagRow{row("a", split, old)}, limit: 5},
		{name: "targeting rule", rows: []DashboardFlagRow{row("a", targeted, old)}, limit: 5},
		{name: "scheduled rollout", rows: []DashboardFlagRow{row("a", scheduled, old)}, limit: 5},
		{name: "experimentation", rows: []DashboardFlagRow{row("a", experiment, old)}, limit: 5},
		{
			name:  "stale and unowned counts once for attention",
			rows:  []DashboardFlagRow{unownedStale, noVersion},
			limit: 5,
			want: TeamDashboard{
				StaleCount: 1, Stale: []StaleFlag{stale(unownedStale, "on")}, UnownedCount: 2, AttentionCount: 2,
			},
		},
		{
			name:  "progressive rollout carries its steps, disabled or not",
			rows:  []DashboardFlagRow{disabledRollout},
			limit: 5,
			want: TeamDashboard{RolloutCount: 1, Rollouts: []DashboardRollout{{
				ID: "rollout", FlagsetID: "fs", Name: "rollout", Disabled: true,
				Initial: &RolloutStep{Variation: str("off"), Date: date("2026-05-01T00:00:00Z")},
				End:     &RolloutStep{Variation: str("on"), Percentage: pct(80), Date: date("2026-07-01T00:00:00Z")},
			}}},
		},
		{
			name:  "a due scheduled step starting a progressive rollout",
			rows:  []DashboardFlagRow{row("a", stepRollout, longAgo)},
			limit: 5,
			want: TeamDashboard{RolloutCount: 1, Rollouts: []DashboardRollout{{
				ID: "a", FlagsetID: "fs", Name: "a",
				Initial: &RolloutStep{Variation: str("off"), Date: date("2026-05-01T00:00:00Z")},
				End:     &RolloutStep{Variation: str("on"), Date: date("2026-07-01T00:00:00Z")},
			}}},
		},
		{name: "a tiny second percentage still gets a bucket", rows: []DashboardFlagRow{row("a", tinySplit, old)}, limit: 5},
		{name: "custom bucketing key", rows: []DashboardFlagRow{row("a", customBucket, old)}, limit: 5},
		{
			name:  "empty bucketing key falls back to the targeting key",
			rows:  []DashboardFlagRow{row("a", emptyBucket, old)},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{stale(row("a", emptyBucket, old), "on")}, AttentionCount: 1},
		},
		{
			name:  "variation with an empty name",
			rows:  []DashboardFlagRow{row("a", emptyName, old)},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{stale(row("a", emptyName, old), "")}, AttentionCount: 1},
		},
		{name: "unknown variation", rows: []DashboardFlagRow{row("a", unknownName, old)}, limit: 5},
		{
			name:  "disabled targeting rule",
			rows:  []DashboardFlagRow{row("a", disabledRule, old)},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{stale(row("a", disabledRule, old), "off")}, AttentionCount: 1},
		},
		{
			name:  "empty scheduled rollout",
			rows:  []DashboardFlagRow{row("a", emptySchedule, old)},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{stale(row("a", emptySchedule, old), "on")}, AttentionCount: 1},
		},
		{
			name:  "rollout ended at 100% over 30 days ago serves its end variation",
			rows:  []DashboardFlagRow{row("a", endedRollout, longAgo)},
			limit: 5,
			want: TeamDashboard{
				StaleCount: 1, Stale: []StaleFlag{staleSince(row("a", endedRollout, longAgo), "on", april)}, AttentionCount: 1,
			},
		},
		{
			name:  "rollout ended at 0% reads as 100%",
			rows:  []DashboardFlagRow{row("a", endedAtZero, longAgo)},
			limit: 5,
			want: TeamDashboard{
				StaleCount: 1, Stale: []StaleFlag{staleSince(row("a", endedAtZero, longAgo), "on", april)}, AttentionCount: 1,
			},
		},
		{name: "rollout ended at 80% is a split", rows: []DashboardFlagRow{row("a", endedAt80, longAgo)}, limit: 5},
		{name: "rollout ended 10 days ago", rows: []DashboardFlagRow{row("a", endedRecently, longAgo)}, limit: 5},
		{name: "scheduled step due 10 days ago", rows: []DashboardFlagRow{row("a", stepRecent, longAgo)}, limit: 5},
		{
			name:  "scheduled step due over 30 days ago",
			rows:  []DashboardFlagRow{row("a", stepApril, longAgo)},
			limit: 5,
			want: TeamDashboard{
				StaleCount: 1, Stale: []StaleFlag{staleSince(row("a", stepApril, longAgo), "off", april)}, AttentionCount: 1,
			},
		},
		{name: "scheduled step disabling the flag", rows: []DashboardFlagRow{row("a", stepDisables, longAgo)}, limit: 5},
		{
			name:  "disabled flag enabled by a due scheduled step",
			rows:  []DashboardFlagRow{enabledByStep},
			limit: 5,
			want:  TeamDashboard{StaleCount: 1, Stale: []StaleFlag{staleSince(enabledByStep, "on", april)}, AttentionCount: 1},
		},
		{
			name:  "disabled rollout enabled by a due scheduled step",
			rows:  []DashboardFlagRow{disabledRow("a", fmt.Sprintf(rolloutEnabledByStep, "2026-05-15T00:00:00Z"))},
			limit: 5,
			want:  TeamDashboard{RolloutCount: 1, Rollouts: []DashboardRollout{steps(false)}},
		},
		{
			name:  "disabled rollout enabled by a pending scheduled step",
			rows:  []DashboardFlagRow{disabledRow("a", fmt.Sprintf(rolloutEnabledByStep, "2026-06-15T00:00:00Z"))},
			limit: 5,
			want:  TeamDashboard{RolloutCount: 1, Rollouts: []DashboardRollout{steps(true)}},
		},
		{name: "every positive share counts, however small", rows: []DashboardFlagRow{row("a", nearlyAll, old)}, limit: 5},
		{
			name:  "rollout ended between the same variation",
			rows:  []DashboardFlagRow{row("a", endedSameVariation, longAgo)},
			limit: 5,
			want: TeamDashboard{
				StaleCount: 1, Stale: []StaleFlag{staleSince(row("a", endedSameVariation, longAgo), "on", april)}, AttentionCount: 1,
			},
		},
		{
			name: "lists the oldest stale flags and the first rollouts up to the limit",
			rows: []DashboardFlagRow{
				row("r1", rollout, recent), row("b", single, old.Add(-time.Hour)), row("r2", rollout, recent),
				row("c", single, old.Add(-2*time.Hour)), row("a", single, old.Add(-time.Hour)),
			},
			limit: 2,
			want: TeamDashboard{
				StaleCount: 3, AttentionCount: 3, RolloutCount: 2,
				Stale: []StaleFlag{
					stale(row("c", single, old.Add(-2*time.Hour)), "on"), stale(row("a", single, old.Add(-time.Hour)), "on"),
				},
				Rollouts: []DashboardRollout{
					{ID: "r1", FlagsetID: "fs", Name: "r1", Initial: &RolloutStep{Variation: str("off"), Date: date("2026-05-01T00:00:00Z")},
						End: &RolloutStep{Variation: str("on"), Percentage: pct(80), Date: date("2026-07-01T00:00:00Z")}},
					{ID: "r2", FlagsetID: "fs", Name: "r2", Initial: &RolloutStep{Variation: str("off"), Date: date("2026-05-01T00:00:00Z")},
						End: &RolloutStep{Variation: str("on"), Percentage: pct(80), Date: date("2026-07-01T00:00:00Z")}},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want.Stale == nil {
				tt.want.Stale = []StaleFlag{}
			}
			if tt.want.Rollouts == nil {
				tt.want.Rollouts = []DashboardRollout{}
			}
			assert.Equal(t, tt.want, BuildTeamDashboard(tt.rows, now, tt.limit))
		})
	}
}

// persisted returns the bytes Studio stores for payload, as
// service.preparePayload does, or false when Studio refuses it. Bytes that
// don't parse stand for a flag without a version, which the dashboard reads too.
func persisted(payload string) (json.RawMessage, bool) {
	raw := json.RawMessage(payload)
	dto, err := ParseFlagPayload(raw)
	if err != nil {
		return raw, true
	}
	if len(ValidateFlagPayload(dto)) > 0 || len(ValidateFlagTags(raw)) > 0 || len(ValidatePayloadText(raw)) > 0 {
		return nil, false
	}
	stored, err := SetFlagTypeMetadata(raw)
	if err == nil {
		stored, err = NormalizeFlagTags(stored)
	}
	if err != nil {
		return nil, false
	}
	// The stored bytes can read differently from the validated ones (TODOS.md,
	// duplicate or case-variant keys): only keep those that validate too.
	if dto, err = ParseFlagPayload(stored); err != nil || len(ValidateFlagPayload(dto)) > 0 {
		return nil, false
	}
	return stored, true
}

// The summary of any payload Studio can persist holds up: no panic, lists
// within the limit, counts consistent.
func FuzzBuildTeamDashboard(f *testing.F) {
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"}}`, false, true)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"percentage":{"on":0,"off":100}}}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"progressiveRollout":{`+
		`"initial":{"variation":"off","date":"2026-03-01T00:00:00Z"},"end":{"variation":"on","date":"2099-01-01T00:00:00Z"}}}}`,
		true, false)
	f.Add(`{"variations":{"on":true,"off":false},"targeting":[{"query":"beta eq true","variation":"on"}],`+
		`"defaultRule":{"variation":"off"}}`, false, false)
	f.Add(`{"variations":{"a":"x","z":"y"},"defaultRule":{"percentage":{"a":100,"z":0.001}}}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"bucketingKey":"company.id","defaultRule":{"variation":"on"}}`, false, false)
	f.Add(`{"variations":{"":true,"off":false},"defaultRule":{"variation":""}}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"targeting":[{"query":"beta eq true","variation":"on","disable":true}],`+
		`"defaultRule":{"variation":"off"}}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},"scheduledRollout":[]}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"progressiveRollout":{`+
		`"initial":{"variation":"off","date":"2026-03-01T00:00:00Z"},"end":{"variation":"on","percentage":0,"date":"2026-04-01T00:00:00Z"}}}}`,
		false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},"scheduledRollout":[`+
		`{"date":"2026-04-01T00:00:00Z","disable":true},{"date":"2099-01-01T00:00:00Z","defaultRule":{"progressiveRollout":{`+
		`"initial":{"variation":"off","date":"2099-01-01T00:00:00Z"},"end":{"variation":"on","date":"2099-02-01T00:00:00Z"}}}}]}`,
		false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},`+
		`"scheduledRollout":[{"date":"2026-04-01T00:00:00Z","defaultRule":{"variation":"off"}}]}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},`+
		`"scheduledRollout":[{"date":"2026-04-01T00:00:00Z","disable":false}]}`, true, false)
	f.Add(`{"variations":{"a":"x","z":"y"},"defaultRule":{"percentage":{"a":99.9995,"z":0.0005}}}`, false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"progressiveRollout":{`+
		`"initial":{"variation":"on","date":"2026-03-01T00:00:00Z"},"end":{"variation":"on","percentage":80,"date":"2026-04-01T00:00:00Z"}}}}`,
		false, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},`+
		`"ScheduledROLLOUT":[{"date":"2026-04-01T00:00:00Z","disable":false}]}`, true, false)
	f.Add(`{"variations":{"on":true,"off":false},"defaultRule":{"variation":"on"},`+
		`"\u0073cheduledRollout":[{"date":"2026-04-01T00:00:00Z","disable":false}]}`, true, false)
	f.Add(``, false, true)
	now := time.Now()
	f.Fuzz(func(t *testing.T, payload string, disabled, unowned bool) {
		stored, ok := persisted(payload)
		if !ok {
			t.Skip()
		}
		r := DashboardFlagRow{
			ID: "f", Name: "f", Disabled: disabled, Unowned: unowned,
			Payload: stored, DistributionChangedAt: now.Add(-2 * StaleAfter),
		}
		d := BuildTeamDashboard([]DashboardFlagRow{r, r}, now, 1)
		assert.LessOrEqual(t, len(d.Stale), 1)
		assert.LessOrEqual(t, len(d.Rollouts), 1)
		assert.LessOrEqual(t, d.StaleCount, 2)
		assert.LessOrEqual(t, d.RolloutCount, 2)
		assert.Equal(t, max(d.StaleCount, d.UnownedCount), d.AttentionCount, "both rows are the same flag shape")
		// Only a scheduled step can enable a disabled flag. Read the schedule as
		// the dashboard does: encoding/json matches keys case-insensitively.
		dto, err := ParseFlagPayload(stored)
		if disabled && (err != nil || dto.Scheduled == nil || len(*dto.Scheduled) == 0) {
			assert.Zero(t, d.StaleCount, "a disabled flag no step enables is never stale")
		}
	})
}
