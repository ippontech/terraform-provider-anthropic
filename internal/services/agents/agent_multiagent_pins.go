// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"sort"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// The version of a multiagent reference decides the tools, permission
// policies, MCP servers and system prompt the delegated agent runs with, and
// anyone who can update agents in the workspace can move it. `version` is
// Optional and Computed, so state alone cannot anchor it: Read stores the
// API's value, and with the attribute unset the plan keeps whatever state
// holds. The versions Terraform's own writes pinned are therefore recorded in
// private state, and a reference the API later holds at another version is
// planned back to the recorded one.

// multiagentPinsPrivateKey names the private-state entry holding multiagentPins.
const multiagentPinsPrivateKey = "multiagent_pins"

// The reference lists of a multiagent object, as keys of multiagentPins.
const (
	pinListAgents    = "agents"
	pinListSubagents = "subagents"
	pinListWorkflows = "workflows"
)

// pinVersions maps a reference list to the version of each agent ID in it.
type pinVersions map[string]map[string]int64

// multiagentPins is what private state records about the reference versions.
type multiagentPins struct {
	// Pinned holds the versions the last Create or Update response carried,
	// or, for a reference never recorded (import, a state written before the
	// record existed), the version the first Read found.
	Pinned pinVersions `json:"pinned,omitempty"`
	// Drifted holds, for each reference the last Read found at another
	// version than the pinned one, the version the API held.
	Drifted pinVersions `json:"drifted,omitempty"`
}

type privateStateReader interface {
	GetKey(ctx context.Context, key string) ([]byte, diag.Diagnostics)
}

type privateStateWriter interface {
	SetKey(ctx context.Context, key string, value []byte) diag.Diagnostics
}

// privateStatePointer is the framework's private-state pointer. It is always
// set when the framework calls Create, Read or Update, and nil when a unit
// test calls the method directly: recordMultiagentPins and
// refreshMultiagentPins then record nothing.
type privateStatePointer interface {
	comparable
	privateStateWriter
}

// multiagentAPIVersions returns the version of every agent reference the API
// holds, by list. A `self` entry is in it under the owner's own ID, which is
// how the API resolves it. An ID a list holds twice (an explicit reference to
// the owner beside a resolved `self`) is left out: the two cannot be told
// apart by ID.
func multiagentAPIVersions(ma anthropic.BetaManagedAgentsMultiagentUnion) pinVersions {
	out := pinVersions{}
	add := func(list string, entries []multiagentRosterEntry) {
		versions, twice := map[string]int64{}, map[string]bool{}
		for _, e := range entries {
			if e.Type != multiagentEntryAgent || e.ID == "" || e.Version == 0 {
				continue
			}
			if _, seen := versions[e.ID]; seen {
				twice[e.ID] = true
			}
			versions[e.ID] = e.Version
		}
		for id := range twice {
			delete(versions, id)
		}
		if len(versions) > 0 {
			out[list] = versions
		}
	}
	if ma.Type == multiagentType20261001 {
		add(pinListSubagents, newMultiagentMemberAPI(ma.Subagents.Type, ma.Subagents.InlineAgents.Type, ma.Subagents.PredefinedAgents).agents)
		add(pinListWorkflows, newMultiagentMemberAPI(ma.Workflows.Type, ma.Workflows.InlineAgents.Type, ma.Workflows.PredefinedAgents).agents)
		return out
	}
	entries := make([]multiagentRosterEntry, 0, len(ma.Agents))
	for _, a := range ma.Agents {
		entries = append(entries, multiagentRosterEntry{Type: a.Type, ID: a.ID, Version: a.Version})
	}
	add(pinListAgents, entries)
	return out
}

// reconcileMultiagentPins compares the versions a Read found with the
// recorded pins. A reference recorded at another version keeps its pin and is
// reported in Drifted; one never recorded is adopted. A recorded reference the
// API no longer lists keeps its pin, so removing it and adding it back at
// another version between two refreshes does not move the pin: only a
// Terraform write (recordMultiagentPins) replaces the record.
func reconcileMultiagentPins(recorded multiagentPins, api pinVersions) multiagentPins {
	out := multiagentPins{Pinned: pinVersions{}, Drifted: pinVersions{}}
	for list, versions := range recorded.Pinned {
		out.Pinned[list] = maps.Clone(versions)
	}
	for list, versions := range api {
		if out.Pinned[list] == nil {
			out.Pinned[list] = map[string]int64{}
		}
		for id, v := range versions {
			pinned, ok := out.Pinned[list][id]
			switch {
			case !ok:
				out.Pinned[list][id] = v
			case pinned != v:
				if out.Drifted[list] == nil {
					out.Drifted[list] = map[string]int64{}
				}
				out.Drifted[list][id] = v
			}
		}
	}
	return out
}

// readMultiagentPins reads the record. One that does not decode (written by
// another provider version, or altered) counts as missing, with a warning: the
// record backs the plan, the resource must stay readable without it, and the
// next Read writes a fresh one from the versions the API holds.
func readMultiagentPins(ctx context.Context, private privateStateReader) (multiagentPins, diag.Diagnostics) {
	var pins multiagentPins
	raw, diags := private.GetKey(ctx, multiagentPinsPrivateKey)
	if diags.HasError() || len(raw) == 0 {
		return pins, diags
	}
	if err := json.Unmarshal(raw, &pins); err != nil {
		diags.AddWarning("Unreadable Multiagent Reference Versions", fmt.Sprintf(
			"The multiagent reference versions recorded in private state cannot be read (%s). "+
				"The record is ignored, and the next refresh replaces it with the versions the API holds.", err))
		return multiagentPins{}, diags
	}
	return pins, diags
}

func writeMultiagentPins(ctx context.Context, private privateStateWriter, pins multiagentPins) diag.Diagnostics {
	raw, err := json.Marshal(pins)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Invalid Private State", fmt.Sprintf("Unable to record the multiagent reference versions: %s", err))
		return diags
	}
	return private.SetKey(ctx, multiagentPinsPrivateKey, raw)
}

// recordMultiagentPins records the versions a Create or Update response
// carries: they are the ones this write pinned. The reference to the agent's
// own ID (a resolved `self`) is left for the next Read to adopt: a write
// creates a new version of that very agent, so the version its response
// resolves `self` to is not known to be the one later reads return, and a pin
// that differed from them would plan an update on every run.
func recordMultiagentPins[W privateStatePointer](ctx context.Context, private W, agent *anthropic.BetaManagedAgentsAgent) diag.Diagnostics {
	var unset W
	if private == unset {
		return nil
	}
	pinned := multiagentAPIVersions(agent.Multiagent)
	for _, versions := range pinned {
		delete(versions, agent.ID)
	}
	return writeMultiagentPins(ctx, private, multiagentPins{Pinned: pinned})
}

// refreshMultiagentPins is the Read side: it reconciles the record with what
// the API holds now.
func refreshMultiagentPins[W privateStatePointer](ctx context.Context, reader privateStateReader, writer W, agent *anthropic.BetaManagedAgentsAgent) diag.Diagnostics {
	var unset W
	if writer == unset {
		return nil
	}
	recorded, diags := readMultiagentPins(ctx, reader)
	if diags.HasError() {
		return diags
	}
	diags.Append(writeMultiagentPins(ctx, writer, reconcileMultiagentPins(recorded, multiagentAPIVersions(agent.Multiagent)))...)
	return diags
}

// ModifyPlan holds every multiagent reference to its recorded pin
// (planPinnedVersion says how, entry by entry). When it changes the plan, the
// agent's own `version` and `updated_at` are planned unknown: the change may
// be the plan's only one, in which case the framework left them at their state
// values, which the update moves. A warning names the references found at
// another version than the pinned one.
func (r *AgentResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	pins, diags := readMultiagentPins(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() || len(pins.Pinned) == 0 {
		return
	}

	var ownerID types.String
	var planned, config types.Object
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &ownerID)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("multiagent"), &planned)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("multiagent"), &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var changes []pinPlanChange
	for _, l := range multiagentReferenceLists(ctx, planned, config) {
		for i := range l.planned {
			if c, ok := planPinnedVersion(l, i, ownerID.ValueString(), pins); ok {
				changes = append(changes, c)
			}
		}
	}
	if len(changes) == 0 {
		return
	}

	var moved []string
	for _, c := range changes {
		if c.set {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, c.path, c.version)...)
		}
		if c.moved != "" {
			moved = append(moved, c.moved)
		}
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("version"), types.Int64Unknown())...)
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("updated_at"), types.StringUnknown())...)
	if len(moved) == 0 {
		return
	}

	sort.Strings(moved)
	resp.Diagnostics.AddAttributeWarning(path.Root("multiagent"), "Multiagent reference version changed outside Terraform",
		"The version of a referenced agent decides the tools, permission policies, MCP servers and system prompt the delegated agent runs with. "+
			"These references no longer hold the version Terraform pinned, and their configuration leaves \"version\" unset:\n\n  - "+
			strings.Join(moved, "\n  - ")+
			"\n\nThe plan sets the pinned version again (a \"self\" entry is sent again for the API to resolve). "+
			"To keep the version found instead, set \"version\" to it in the configuration: the apply then records it as the pin.")
}

// pinPlanChange is what ModifyPlan does for one reference entry.
type pinPlanChange struct {
	// path and version are the entry's `version` attribute and the value to
	// plan for it, when set is true. Without set, the entry only needs the
	// update that records its pin.
	path    path.Path
	version types.Int64
	set     bool
	// moved describes a reference found at another version than the pinned
	// one, for the warning; empty otherwise.
	moved string
}

// planPinnedVersion decides what the plan does for entry i of list l:
//   - an `agent` entry whose `version` the configuration leaves unset plans
//     its recorded pin, whether the last Read found the reference at another
//     version (state holds that one) or the reference is new to state (planned
//     unknown: removed outside Terraform and added back by this plan, it would
//     otherwise be sent without a version and take the latest one);
//   - an `agent` entry whose configured `version` is not the recorded pin
//     needs an update for the pin to follow the configuration, even when
//     state already holds that version (it was set outside Terraform and the
//     configuration accepts it): without it, removing `version` later would
//     plan the older pin back;
//   - a `self` entry holds no version in state, so one the last Read found
//     resolved to another version plans an unknown `version`, which forces the
//     update that sends `self` again.
func planPinnedVersion(l multiagentReferenceList, i int, ownerID string, pins multiagentPins) (pinPlanChange, bool) {
	entry, configured := l.planned[i], l.config[i].Version
	change := pinPlanChange{path: l.path.AtListIndex(i).AtName("version"), set: true}
	if configured.IsUnknown() {
		return change, false
	}
	switch entry.Type.ValueString() {
	case multiagentEntryAgent:
		id := entry.ID.ValueString()
		pinned, recorded := pins.Pinned[l.name][id]
		if !recorded {
			return change, false
		}
		if !configured.IsNull() {
			return pinPlanChange{}, configured.ValueInt64() != pinned
		}
		change.version = types.Int64Value(pinned)
		if found, drifted := pins.Drifted[l.name][id]; drifted {
			change.moved = fmt.Sprintf("%s: agent %q is at version %d, Terraform pinned version %d", l.path, id, found, pinned)
		}
		return change, !entry.Version.Equal(change.version)
	case multiagentEntrySelf:
		found, drifted := pins.Drifted[l.name][ownerID]
		if !drifted || !configured.IsNull() {
			return change, false
		}
		change.version = types.Int64Unknown()
		change.moved = fmt.Sprintf("%s: self %q is at version %d, Terraform pinned version %d", l.path, ownerID, found, pins.Pinned[l.name][ownerID])
		return change, true
	}
	return change, false
}

// multiagentReferenceList is one reference list of a planned multiagent
// object, with the configuration's entries at the same indexes.
type multiagentReferenceList struct {
	name    string
	path    path.Path
	planned []agentMultiagentEntryModel
	config  []agentMultiagentEntryModel
}

// multiagentReferenceLists returns the reference lists the plan and the
// configuration both hold with the same number of entries: none of the lists
// is Computed, so a planned list is the configured one. A list with an unknown
// value (the list, an entry, or an object above it) is left out.
func multiagentReferenceLists(ctx context.Context, planned, config types.Object) []multiagentReferenceList {
	var pm, cm agentMultiagentModel
	if !decodeKnownObject(ctx, planned, &pm) || !decodeKnownObject(ctx, config, &cm) {
		return nil
	}
	root := path.Root("multiagent")
	var out []multiagentReferenceList
	add := func(name string, p path.Path, plannedList, configList types.List, decode func(types.List) ([]agentMultiagentEntryModel, bool)) {
		pe, ok := decode(plannedList)
		if !ok {
			return
		}
		ce, ok := decode(configList)
		if !ok || len(ce) != len(pe) {
			return
		}
		out = append(out, multiagentReferenceList{name: name, path: p, planned: pe, config: ce})
	}

	add(pinListAgents, root.AtName("agents"), pm.Agents, cm.Agents, func(l types.List) ([]agentMultiagentEntryModel, bool) {
		if l.IsNull() || l.IsUnknown() {
			return nil, false
		}
		var entries []agentMultiagentEntryModel
		return entries, !l.ElementsAs(ctx, &entries, false).HasError()
	})
	member := func(name string, plannedObj, configObj types.Object) {
		var pmm, cmm agentMultiagentMemberModel
		if !decodeKnownObject(ctx, plannedObj, &pmm) || !decodeKnownObject(ctx, configObj, &cmm) {
			return
		}
		add(name, root.AtName(name).AtName("predefined_agents"), pmm.PredefinedAgents, cmm.PredefinedAgents,
			func(l types.List) ([]agentMultiagentEntryModel, bool) {
				if l.IsNull() || l.IsUnknown() {
					return nil, false
				}
				entries, d := predefinedAgentEntries(ctx, l)
				return entries, !d.HasError()
			})
	}
	member(pinListSubagents, pm.Subagents, cm.Subagents)
	member(pinListWorkflows, pm.Workflows, cm.Workflows)
	return out
}

// decodeKnownObject decodes obj into target and reports whether it could: a
// null or unknown object, or one holding an unknown element, cannot.
func decodeKnownObject(ctx context.Context, obj types.Object, target any) bool {
	if obj.IsNull() || obj.IsUnknown() {
		return false
	}
	return !obj.As(ctx, target, basetypes.ObjectAsOptions{}).HasError()
}
