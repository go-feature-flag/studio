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
	// StaleCount counts the enabled flags that have served one variation to
	// every evaluation context with a targeting key for 30 days: no distribution
	// change, due scheduled step or rollout end in that time, and no scheduled
	// step still to come. A finished progressive rollout serving its end
	// variation to everyone counts. See servedToEveryone for the rule.
	StaleCount int `json:"staleCount"`
	// Stale lists the first stale flags, unchanged the longest first.
	Stale []StaleFlag `json:"stale"`
	// UnownedCount counts the flags whose current version has no author.
	UnownedCount int `json:"unownedCount"`
	// AttentionCount counts the flags that are stale, unowned or both.
	AttentionCount int `json:"attentionCount"`
	// RolloutCount counts the flags whose default rule, with its due scheduled
	// steps, is a progressive rollout that hasn't reached its end date.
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
	Variation string `json:"variation"`
	// ServedSince is when the flag started serving it to everyone, as far as
	// Studio knows: the last distribution change, due scheduled step or rollout end.
	ServedSince time.Time `json:"servedSince"`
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

// BuildTeamDashboard summarizes rows (most recently updated first) as GO
// Feature Flag evaluates them at now, listing at most limit stale flags and
// running rollouts.
func BuildTeamDashboard(rows []DashboardFlagRow, now time.Time, limit int) TeamDashboard {
	d := TeamDashboard{Stale: []StaleFlag{}, Rollouts: []DashboardRollout{}}
	staleBefore := now.Add(-StaleAfter)
	for _, r := range rows {
		f, lastStep, pending := evaluatedFlag(r.Payload, r.Disabled, now)
		if pr := runningRollout(&f, now); pr != nil {
			d.RolloutCount++
			if len(d.Rollouts) < limit {
				d.Rollouts = append(d.Rollouts, DashboardRollout{
					ID: r.ID, FlagsetID: r.FlagsetID, Name: r.Name, Disabled: f.IsDisable(),
					Initial: rolloutStep(pr.Initial), End: rolloutStep(pr.End),
				})
			}
		}
		stale := false
		if !pending {
			if variation, since, ok := servedToEveryone(&f, now); ok {
				since = latest(r.DistributionChangedAt, lastStep, since)
				if stale = !since.After(staleBefore); stale {
					d.Stale = append(d.Stale, StaleFlag{
						ID: r.ID, FlagsetID: r.FlagsetID, Name: r.Name, Variation: variation, ServedSince: since,
					})
				}
			}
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
		return cmp.Or(a.ServedSince.Compare(b.ServedSince), cmp.Compare(a.Name, b.Name))
	})
	d.Stale = d.Stale[:min(limit, len(d.Stale))]
	return d
}

// evaluatedFlag parses payload and merges in the scheduled steps due at now,
// as GO Feature Flag does before evaluating. Like the goff_flags view, the
// flag's disabled state is the payload's disable, which a due step can
// override. lastStep is the latest due step's
// date; pending reports a step still to come. A payload that doesn't parse
// (a flag without a version) yields an empty flag.
func evaluatedFlag(
	payload json.RawMessage, disabled bool, now time.Time,
) (f flag.InternalFlag, lastStep time.Time, pending bool) {
	dto, err := ParseFlagPayload(payload)
	if err != nil {
		return f, lastStep, false
	}
	f = dto.Convert()
	f.Disable = &disabled
	// flagAt merges steps into the default rule, which validation requires.
	if f.Scheduled == nil || f.DefaultRule == nil {
		return f, lastStep, false
	}
	for _, step := range *f.Scheduled {
		switch {
		case step.Date == nil:
		case step.Date.After(now):
			pending = true
		default:
			lastStep = latest(lastStep, *step.Date)
		}
	}
	return flagAt(f, now), lastStep, pending
}

// runningRollout returns f's default progressive rollout unless its end date
// has passed: from then on GO Feature Flag serves the end percentage.
func runningRollout(f *flag.InternalFlag, now time.Time) *flag.ProgressiveRollout {
	rule := f.GetDefaultRule()
	if rule == nil || rule.ProgressiveRollout == nil {
		return nil
	}
	if end := rule.ProgressiveRollout.End; end != nil && end.Date != nil && !now.Before(*end.Date) {
		return nil
	}
	return rule.ProgressiveRollout
}

// servedToEveryone returns the variation f serves at now to every evaluation
// context with a targeting key, and for a finished rollout the end date it has
// done so since. It follows GO Feature Flag's selection: disabled targeting
// rules are skipped, then the default rule's progressive rollout, percentages
// or variation applies, and a custom bucketing key fails the contexts that
// lack it. A finished rollout serves its end percentage, so one variation when
// that is 100% or both steps name the same variation.
//
// Studio is stricter than GO Feature Flag in two places. A flag with an
// experimentation window never counts, as it stops serving once the window
// closes. A split counts only with a single non-zero share: GO Feature Flag
// truncates bucket bounds, so a tiny share can get no bucket at all, but
// Studio doesn't re-derive that arithmetic.
func servedToEveryone(f *flag.InternalFlag, now time.Time) (string, time.Time, bool) {
	rule := f.GetDefaultRule()
	if rule == nil || f.IsDisable() || f.Experimentation != nil || f.GetBucketingKey() != "" ||
		slices.ContainsFunc(f.GetRules(), func(r flag.Rule) bool { return !r.IsDisable() }) {
		return "", time.Time{}, false
	}
	var variation string
	var since time.Time
	switch pr := rule.ProgressiveRollout; {
	case pr != nil:
		if !rolloutEnded(pr, now) ||
			(!servesAllAtEnd(pr.End.Percentage) && *pr.Initial.Variation != *pr.End.Variation) {
			return "", time.Time{}, false
		}
		variation, since = *pr.End.Variation, *pr.End.Date
	case len(rule.GetPercentages()) > 0:
		var ok bool
		if variation, ok = onlyShare(rule.GetPercentages()); !ok {
			return "", time.Time{}, false
		}
	case rule.VariationResult != nil:
		variation = *rule.VariationResult
	default:
		return "", time.Time{}, false
	}
	if _, known := f.GetVariations()[variation]; !known {
		return "", time.Time{}, false
	}
	return variation, since, true
}

// rolloutEnded reports whether pr is complete enough for GO Feature Flag to
// evaluate (it errors otherwise) and its end date has passed.
func rolloutEnded(pr *flag.ProgressiveRollout, now time.Time) bool {
	i, e := pr.Initial, pr.End
	return i != nil && i.Date != nil && i.Variation != nil && e != nil && e.Date != nil && e.Variation != nil &&
		e.Date.After(*i.Date) && !now.Before(*e.Date)
}

// servesAllAtEnd mirrors GO Feature Flag reading a missing, 0 or over-100 end
// percentage as 100.
func servesAllAtEnd(pct *float64) bool {
	return pct == nil || *pct == 0 || *pct >= 100
}

// onlyShare returns the single variation with a non-zero share of a split.
func onlyShare(pcts map[string]float64) (string, bool) {
	name, n := "", 0
	for v, p := range pcts {
		if p != 0 {
			name, n = v, n+1
		}
	}
	return name, n == 1 && pcts[name] > 0
}

// latest returns the latest of dates.
func latest(dates ...time.Time) time.Time {
	return slices.MaxFunc(dates, time.Time.Compare)
}
