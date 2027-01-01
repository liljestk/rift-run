// The Frostline campaign is an ordered list of stages. Profiles store the
// committed stage index, which only advances on a successful extraction with
// the stage objective complete. Stage IDs are fixed so saved indexes stay valid.
package main

import (
	"errors"
	"fmt"
	"strings"
)

type campaignStage struct {
	ID, Name, Goal, Unlock string
	Objective              string
	Site                   string `json:",omitempty"`
	Target                 int
}

// campaignRun is the per-raid campaign state shown in the HUD.
type campaignRun struct {
	Stage        int  `json:",omitempty"`
	StageDone    bool `json:",omitempty"`
	StageBlocked bool `json:",omitempty"`
}

var campaign = content.Campaign.Entries

var campaignIDs = []string{"first_light", "dead_air", "something_below", "structural_problems", "the_warden"}

func (s campaignStage) goal() objectiveDef {
	return objectiveDef{s.Objective, s.Site, s.Target}
}

func validateCampaign(stages entries[campaignStage], sites map[string]bool) error {
	if stages.Version != 1 || len(stages.Entries) != len(campaignIDs) {
		return errors.New("invalid campaign definitions")
	}
	for i, s := range stages.Entries {
		if s.ID != campaignIDs[i] {
			return fmt.Errorf("campaign stage %d must be %q", i, campaignIDs[i])
		}
		if strings.TrimSpace(s.Name) == "" || strings.TrimSpace(s.Goal) == "" || strings.TrimSpace(s.Unlock) == "" {
			return fmt.Errorf("incomplete campaign stage %q", s.ID)
		}
		if !s.goal().valid(sites) {
			return fmt.Errorf("invalid campaign objective %q", s.ID)
		}
	}
	return nil
}

// campaignProgress marks the stage done once its objective finishes. Done is
// sticky for the raid. Blocked means it cannot finish this raid.
func (r *Raid) campaignProgress(p *Pilot) {
	hookStepChapter(r, p)
	if p.Stage < 0 || p.Stage >= len(campaign) || p.StageDone {
		p.StageBlocked = false
		return
	}
	g := campaign[p.Stage].goal()
	progress, open := r.objectiveState(p, g)
	p.StageDone = progress >= g.Target
	p.StageBlocked = !p.StageDone && !open
}

// advanceCampaign commits the stage after a successful extraction. The stage
// must match the committed stage, so a replayed or stale result changes nothing.
func (p *Profile) advanceCampaign(stage int, done, extracted bool) {
	if extracted && done && stage == p.Campaign && p.Campaign < len(campaign) {
		p.Campaign++
	}
}
