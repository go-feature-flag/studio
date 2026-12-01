package model

import (
	"cmp"
	"encoding/json"
	"slices"
	"time"

	"github.com/thomaspoignant/go-feature-flag/modules/core/flag"
)

// StaleAfter is how long an enabled flag must serve one variation to everyone,
// with no distribution change, before the home dashboard calls it stale.
const StaleAfter = 30 * 24 * time.Hour

// DashboardFlagRow is a live flag as the home dashboard summary reads it.
type DashboardFlagRow struct {
	ID        string
	FlagsetID string
	Name      string
	Disabled  bool
	// Unowned is true when the current version has no author.
	Unowned bool
	Payload json.RawMessage
	// DistributionChangedAt is when a saved version last changed what the flag
	// serves: any payload field but metadata, trackEvents and version. Enabling
	// or disabling the flag doesn't move it.
	DistributionChangedAt time.Time
}

// TeamDashboard summarizes a team's live flags for the home dashboard.
type TeamDashboard struct {
	// StaleCount counts the enabled flags serving one variation to everyone (no
	// targeting rule, scheduled rollout or experimentation, and a default rule
	// with a single variation or one at 100%) whose distribution hasn't changed
	// for 30 days.
	StaleCount int `json:"staleCount"`
	// Stale lists the first stale flags, unchanged the longest first.
	Stale []StaleFlag `json:"stale"`
	// UnownedCount counts the flags whose current version has no author.
	UnownedCount int `json:"unownedCount"`
	// AttentionCount counts the flags that are stale, unowned or both.
	AttentionCount int `json:"attentionCount"`
	// RolloutCount counts the flags whose default rule is a progressive rollout.
	RolloutCount int `json:"rolloutCount"`
	// Rollouts lists the first of those flags, most recently updated first.
	Rollouts []DashboardRollout `json:"rollouts"`
}

// StaleFlag is a stale flag listed on the home dashboard.
type StaleFlag struct {
	ID        string `json:"id"`
	FlagsetID string `json:"flagsetId"`
	Name      string `json:"name"`
	// Variation is the variation served to everyone.
	Variation             string    `json:"variation"`
	DistributionChangedAt time.Time `json:"distributionChangedAt"`
}

// DashboardRollout is a flag whose default rule is a progressive rollout.
type DashboardRollout struct {
	ID        string `json:"id"`
	FlagsetID string `json:"flagsetId"`
	Name      string `json:"name"`
	Disabled  bool   `json:"disabled"`
	// Initial and End are the rollout steps as stored: GO Feature Flag reads a
	// missing initial percentage as 0 and a missing end one as 100.
	Initial *RolloutStep `json:"initial,omitempty"`
	End     *RolloutStep `json:"end,omitempty"`
}

// RolloutStep mirrors GO Feature Flag's flag.ProgressiveRolloutStep, which
// swag can't document.
type RolloutStep struct {
	Variation  *string    `json:"variation,omitempty"`
	Percentage *float64   `json:"percentage,omitempty"`
	Date       *time.Time `json:"date,omitempty"`
}

func rolloutStep(s *flag.ProgressiveRolloutStep) *RolloutStep {
	if s == nil {
		return nil
	}
	return &RolloutStep{Variation: s.Variation, Percentage: s.Percentage, Date: s.Date}
}

// BuildTeamDashboard summarizes rows (most recently updated first) at now,
// listing at most limit stale flags and rollouts. Payloads are read with GO
// Feature Flag's own types, so rule precedence matches evaluation.
func BuildTeamDashboard(rows []DashboardFlagRow, now time.Time, limit int) TeamDashboard {
	d := TeamDashboard{Stale: []StaleFlag{}, Rollouts: []DashboardRollout{}}
	staleBefore := now.Add(-StaleAfter)
	for _, r := range rows {
		var f flag.InternalFlag
		if dto, err := ParseFlagPayload(r.Payload); err == nil {
			f = dto.Convert()
		}
		if rule := f.GetDefaultRule(); rule != nil && rule.ProgressiveRollout != nil {
			d.RolloutCount++
			if len(d.Rollouts) < limit {
				pr := rule.ProgressiveRollout
				d.Rollouts = append(d.Rollouts, DashboardRollout{
					ID: r.ID, FlagsetID: r.FlagsetID, Name: r.Name, Disabled: r.Disabled,
					Initial: rolloutStep(pr.Initial), End: rolloutStep(pr.End),
				})
			}
		}
		variation, stale := "", false
		if !r.Disabled && !r.DistributionChangedAt.After(staleBefore) {
			variation, stale = servedToEveryone(&f)
		}
		if stale {
			d.Stale = append(d.Stale, StaleFlag{
				ID: r.ID, FlagsetID: r.FlagsetID, Name: r.Name, Variation: variation,
				DistributionChangedAt: r.DistributionChangedAt,
			})
		}
		if r.Unowned {
			d.UnownedCount++
		}
		if stale || r.Unowned {
			d.AttentionCount++
		}
	}
	d.StaleCount = len(d.Stale)
	slices.SortStableFunc(d.Stale, func(a, b StaleFlag) int {
		return cmp.Or(a.DistributionChangedAt.Compare(b.DistributionChangedAt), cmp.Compare(a.Name, b.Name))
	})
	d.Stale = d.Stale[:min(limit, len(d.Stale))]
	return d
}

// servedToEveryone returns the variation f serves to every evaluation context,
// if any. GO Feature Flag applies a default rule's percentages before its
// variation, and IsDynamic is false only when no percentage split applies.
func servedToEveryone(f *flag.InternalFlag) (string, bool) {
	rule := f.GetDefaultRule()
	if rule == nil || rule.IsDynamic() || len(f.GetRules()) > 0 || f.Scheduled != nil || f.Experimentation != nil {
		return "", false
	}
	for name, pct := range rule.GetPercentages() {
		if pct == 100 {
			return name, true
		}
	}
	v := rule.GetVariationResult()
	return v, v != ""
}
