// The HTTP host and WASM worker publish the same versioned feed. Only
// "raid" is replaceable. Everything else uses ordered delivery.
package main

import (
	"encoding/json"
	"slices"
)

const protocolVersion = 2

type catalogMessage struct {
	V           int
	Type        string
	Tools       []Tool
	RealStarter int
	Workshop    workshopCatalog
	ArmorShop   []plate
	Formats     []raidFormat
	Sectors     []sectorDef
	Loot        lootCatalog
	Hideout     hideoutCatalog
	Chapters    []chapterMission
	Endgame     endgameCatalog
	Suits       []Suit
	Contracts   []Contract
	Campaign    []campaignStage
	Depth       depthView
	Regions     []tierInfo
	Elements    elementConfig
	RouteXP     routeRates
	Skills      []skillDef
	Gadgets     []gadgetDef
	Named       []namedDef
}

func gameCatalog() catalogMessage {
	formats := slices.Clone(content.Formats)
	if len(formats) > modeFrontier {
		formats[modeFrontier].RealSeconds = formatForRule(false, true).Seconds
	}
	return catalogMessage{
		protocolVersion, "catalog", tools, handgunID, workshop, armorShop,
		formats, content.Sectors.Entries, content.Loot, content.Hideout, content.Chapters.Entries, content.Endgame,
		suits, contracts, campaign, content.Caves.clientView(), regions, content.Elements, rates(),
		catalogSkills(), catalogGadgets(), catalogNamed(),
	}
}

// Explicit projection keeps IP, legacy migration flags and custody data private.
type profileView struct {
	Name                              string
	XP, Bank, Earned, Runs, Completed int
	Stash                             [storageSize]int
	Locker                            [armorSlots * armorGrades]int
	CampaignStage                     int
	Career                            career
	Repeats, RealTier                 int
}

func publicProfile(p *Profile) profileView {
	return profileView{p.Name, p.XP, p.Bank, p.Earned, p.Runs, p.completedMask(), p.Stash, p.Locker, p.Campaign, p.Career,
		p.completionMask(introClears), p.Career.tier()}
}

type wireMessage struct {
	Board         *bulletin              `json:",omitempty"`
	Layers        []stratum              `json:",omitempty"`
	Chart         []districtSurvey       `json:",omitempty"`
	Death         *RunReport             `json:",omitempty"`
	SectorPop     map[string]string      `json:",omitempty"`
	Anomalies     map[string]anomalyView `json:",omitempty"`
	Community     *communityView         `json:",omitempty"`
	V             int
	Type          string
	Revision, Seq uint64
	*frame
	Profile *profileView `json:",omitempty"`
	Receipt *RunReport   `json:",omitempty"`
	WorkAck string       `json:",omitempty"`
	Error   string       `json:",omitempty"`
}

type feed struct {
	post          string
	board         *bulletin
	pilot         *Pilot
	status        string
	profile       profileView
	receipt       *RunReport
	revision, seq uint64
	failure, ack  string
}

func (f *feed) message(kind string) wireMessage {
	f.seq++
	return wireMessage{V: protocolVersion, Type: kind, Revision: f.revision, Seq: f.seq}
}

// Each reliable transition ends with a complete view. An unordered stream
// packet cannot overtake that view or resurrect a previous deployment.
func (f *feed) publish(r *Raid, id string, profile *Profile, real, compact bool) []wireMessage {
	p := r.Players[id]
	live := p.Status == "live" || p.Status == "spectating"
	view := publicProfile(profile)
	changed := f.revision == 0 || f.profile != view
	transition := changed || f.transition(p)
	if !live && !transition {
		return nil
	}
	kind := "raid"
	var out []wireMessage
	if transition {
		f.revision++
		kind = "enter"
		if !live {
			kind = "lobby"
		}
		if changed {
			msg := f.message("profile")
			msg.Profile = &view
			out = append(out, msg)
		}
		if f.receipt != p.Report && p.Report != nil && committed(p) {
			msg := f.message("receipt")
			msg.Receipt = p.Report
			out = append(out, msg)
		}
		if f.failure != "" {
			msg := f.message("error")
			msg.Error = f.failure
			out = append(out, msg)
			f.failure = ""
		}
		f.pilot = p
		f.profile = view
		f.receipt = p.Report
		f.status = p.Status
	}
	msg := f.message(kind)
	msg.Board, f.board = f.board, nil
	msg.WorkAck = f.ack
	f.ack = ""
	snapshot := r.snapshot(id)
	snapshot.Return = profile.preview(p)
	snapshot.Real, snapshot.Compact = real, compact
	if transition && !committed(p) {
		msg.Death = p.Report
	}
	msg.survey(r)
	msg.frame = &snapshot
	return append(out, msg)
}

func (msg *wireMessage) survey(r *Raid) {
	if msg.Type == "enter" || msg.Type == "lobby" {
		msg.Anomalies = hookActiveAnomalies()
	}
	if msg.Type == "enter" {
		msg.Chart = r.Chart
		if r.matterField != nil {
			msg.Layers = r.layers
		}
	}
}

func (f *feed) transition(p *Pilot) bool {
	return f.board != nil || f.pilot != p || f.status != p.Status || f.receipt != p.Report || f.failure != "" || f.ack != ""
}

func encodeBatch(messages []wireMessage) ([]json.RawMessage, error) {
	out := make([]json.RawMessage, 0, len(messages))
	for i := range messages {
		data, err := json.Marshal(&messages[i])
		if err != nil {
			return nil, err
		}
		out = append(out, data)
	}
	return out, nil
}

func committed(p *Pilot) bool { return p.release == nil || *p.release }
