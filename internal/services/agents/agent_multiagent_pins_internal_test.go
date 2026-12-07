// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/ippontech/terraform-provider-anthropic/internal/oauthtest"
)

func TestMultiagentAPIVersions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		multiagent string
		want       pinVersions
	}{
		{name: "no multiagent", multiagent: ``, want: pinVersions{}},
		{
			name: "coordinator: agents by id, the advisor left out",
			multiagent: `,"multiagent":{"type":"coordinator","agents":[
				{"type":"agent","id":"agent_b","version":3},{"type":"agent","id":"agent_owner","version":2},
				{"type":"advisor","model":"claude-opus-4-6"}]}`,
			want: pinVersions{"agents": {"agent_b": 3, "agent_owner": 2}},
		},
		{
			name: "an id listed twice cannot be told apart",
			multiagent: `,"multiagent":{"type":"coordinator","agents":[
				{"type":"agent","id":"agent_owner","version":3},{"type":"agent","id":"agent_owner","version":2},
				{"type":"agent","id":"agent_b","version":1}]}`,
			want: pinVersions{"agents": {"agent_b": 1}},
		},
		{
			name: "multiagent_20261001: one record per list",
			multiagent: `,"multiagent":{"type":"multiagent_20261001","advisor":{"type":"disabled"},
				"subagents":{"type":"enabled","inline_agents":{"type":"disabled"},"predefined_agents":[{"type":"agent","id":"agent_b","version":3}]},
				"workflows":{"type":"enabled","inline_agents":{"type":"enabled"},"predefined_agents":[{"type":"agent","id":"agent_b","version":5}]}}`,
			want: pinVersions{"subagents": {"agent_b": 3}, "workflows": {"agent_b": 5}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := multiagentAPIVersions(apiAgentWithMultiagent(t, tt.multiagent).Multiagent)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReconcileMultiagentPins(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		recorded multiagentPins
		api      pinVersions
		want     multiagentPins
	}{
		{
			name: "nothing recorded: the versions found are adopted",
			api:  pinVersions{"agents": {"agent_b": 3}},
			want: multiagentPins{Pinned: pinVersions{"agents": {"agent_b": 3}}, Drifted: pinVersions{}},
		},
		{
			name:     "same versions",
			recorded: multiagentPins{Pinned: pinVersions{"agents": {"agent_b": 3}}},
			api:      pinVersions{"agents": {"agent_b": 3}},
			want:     multiagentPins{Pinned: pinVersions{"agents": {"agent_b": 3}}, Drifted: pinVersions{}},
		},
		{
			name:     "another version keeps the pin and is reported; a new reference is adopted",
			recorded: multiagentPins{Pinned: pinVersions{"agents": {"agent_b": 3}}},
			api:      pinVersions{"agents": {"agent_b": 7, "agent_c": 1}},
			want: multiagentPins{
				Pinned:  pinVersions{"agents": {"agent_b": 3, "agent_c": 1}},
				Drifted: pinVersions{"agents": {"agent_b": 7}},
			},
		},
		{
			name: "back to the pinned version: the earlier report is dropped",
			recorded: multiagentPins{
				Pinned:  pinVersions{"agents": {"agent_b": 3}},
				Drifted: pinVersions{"agents": {"agent_b": 7}},
			},
			api:  pinVersions{"agents": {"agent_b": 3}},
			want: multiagentPins{Pinned: pinVersions{"agents": {"agent_b": 3}}, Drifted: pinVersions{}},
		},
		{
			name:     "a reference the API no longer lists keeps its pin, in its own list",
			recorded: multiagentPins{Pinned: pinVersions{"subagents": {"agent_b": 3}}},
			api:      pinVersions{"workflows": {"agent_b": 7}},
			want: multiagentPins{
				Pinned:  pinVersions{"subagents": {"agent_b": 3}, "workflows": {"agent_b": 7}},
				Drifted: pinVersions{},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := reconcileMultiagentPins(tt.recorded, tt.api); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// --- The finding's scenario, through the protocol server ---

// readPrivate, planPrivate and applyPrivate are agentProtocol's read, plan and
// apply with the resource's private state carried along, as Terraform does.
func (p agentProtocol) readPrivate(state tftypes.Value, private []byte) (tftypes.Value, []byte) {
	p.t.Helper()
	resp, err := p.server.ReadResource(context.Background(), &tfprotov6.ReadResourceRequest{
		TypeName: "anthropic_agent", CurrentState: p.dynamic(state), Private: private,
	})
	if err != nil {
		p.t.Fatalf("read: %s", err)
	}
	return p.decode(resp.NewState, resp.Diagnostics), resp.Private
}

// planPrivate also returns the plan's warnings, summary and detail joined.
func (p agentProtocol) planPrivate(prior, config, proposed tftypes.Value, private []byte) (tftypes.Value, []byte, []string) {
	p.t.Helper()
	resp, err := p.server.PlanResourceChange(context.Background(), &tfprotov6.PlanResourceChangeRequest{
		TypeName: "anthropic_agent", PriorState: p.dynamic(prior), Config: p.dynamic(config), ProposedNewState: p.dynamic(proposed),
		PriorPrivate: private,
	})
	if err != nil {
		p.t.Fatalf("plan: %s", err)
	}
	var warnings []string
	for _, d := range resp.Diagnostics {
		if d.Severity == tfprotov6.DiagnosticSeverityWarning {
			warnings = append(warnings, d.Summary+": "+d.Detail)
		}
	}
	return p.decode(resp.PlannedState, resp.Diagnostics), resp.PlannedPrivate, warnings
}

func (p agentProtocol) applyPrivate(prior, config, planned tftypes.Value, private []byte) (tftypes.Value, []byte) {
	p.t.Helper()
	resp, err := p.server.ApplyResourceChange(context.Background(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName: "anthropic_agent", PriorState: p.dynamic(prior), Config: p.dynamic(config), PlannedState: p.dynamic(planned),
		PlannedPrivate: private,
	})
	if err != nil {
		p.t.Fatalf("apply: %s", err)
	}
	return p.decode(resp.NewState, resp.Diagnostics), resp.Private
}

// pinShape is one place a reference list lives: the configuration references
// agent_b, then `self`, in that list.
type pinShape struct {
	name string
	// api is the multiagent object the API returns, agent_b and the resolved
	// self at the given versions.
	api func(b, self int64) string
	// model is the Terraform multiagent object, with agent_b's version.
	model func(t *testing.T, b types.Int64) types.Object
}

// pinRefsJSON is the reference list the API returns: agent_b at version b
// (left out when b is 0, a reference removed outside Terraform), then the
// resolved self.
func pinRefsJSON(b, self int64) string {
	refs := fmt.Sprintf(`{"type":"agent","id":"agent_1","version":%d}]`, self)
	if b == 0 {
		return "[" + refs
	}
	return fmt.Sprintf(`[{"type":"agent","id":"agent_b","version":%d},`, b) + refs
}

var pinShapes = []pinShape{
	{
		name: "coordinator agents",
		api: func(b, self int64) string {
			return fmt.Sprintf(`{"type":"coordinator","agents":%s}`, pinRefsJSON(b, self))
		},
		model: func(t *testing.T, b types.Int64) types.Object {
			t.Helper()
			return multiagentObj(t,
				multiagentEntryObj(t, "agent", types.StringValue("agent_b"), b, strNull),
				multiagentEntryObj(t, "self", strNull, int64Null, strNull))
		},
	},
	{
		name: "subagents.predefined_agents",
		api: func(b, self int64) string {
			return fmt.Sprintf(`{"type":"multiagent_20261001","advisor":{"type":"disabled"},
				"subagents":{"type":"enabled","inline_agents":{"type":"disabled"},
					"predefined_agents":%s},
				"workflows":{"type":"enabled","inline_agents":{"type":"enabled"},"predefined_agents":[]}}`, pinRefsJSON(b, self))
		},
		model: func(t *testing.T, b types.Int64) types.Object {
			t.Helper()
			return multiagent20261001Obj(t, memberObj(t, boolNull, types.BoolValue(false),
				predefinedObj(t, "agent", types.StringValue("agent_b"), b),
				predefinedObj(t, "self", strNull, int64Null)), noMember, "")
		},
	},
	{
		name: "workflows.predefined_agents",
		api: func(b, self int64) string {
			return fmt.Sprintf(`{"type":"multiagent_20261001","advisor":{"type":"disabled"},
				"subagents":{"type":"enabled","inline_agents":{"type":"enabled"},"predefined_agents":[]},
				"workflows":{"type":"enabled","inline_agents":{"type":"disabled"},
					"predefined_agents":%s}}`, pinRefsJSON(b, self))
		},
		model: func(t *testing.T, b types.Int64) types.Object {
			t.Helper()
			return multiagent20261001Obj(t, noMember, memberObj(t, boolNull, types.BoolValue(false),
				predefinedObj(t, "agent", types.StringValue("agent_b"), b),
				predefinedObj(t, "self", strNull, int64Null)), "")
		},
	},
}

// pinAgent is the fake API's agent: its own version, and the versions its
// agent_b and resolved self references hold.
type pinAgent struct {
	mu               sync.Mutex
	shape            pinShape
	version, b, self int64
	updates          []string
}

var agentBVersionInBody = regexp.MustCompile(`"id":"agent_b","type":"agent","version":(\d+)`)

// ServeHTTP answers a read with the agent, and an update as the API does: a
// new agent version, agent_b at the version sent (the latest, 9, when none
// is), and a `self` entry resolved to the new version.
func (a *pinAgent) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if r.Method == http.MethodPost {
		body, _ := io.ReadAll(r.Body)
		a.updates = append(a.updates, string(body))
		a.version++
		a.b = 9
		if m := agentBVersionInBody.FindStringSubmatch(string(body)); m != nil {
			a.b, _ = strconv.ParseInt(m[1], 10, 64)
		}
		if strings.Contains(string(body), `{"type":"self"}`) {
			a.self = a.version
		}
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = fmt.Fprintf(w, `{"id":"agent_1","name":"n","model":{"id":"claude-sonnet-4-6"},"version":%d,
		"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:0%dZ","tools":[],"multiagent":%s}`,
		a.version, a.version, a.shape.api(a.b, a.self))
}

// repin is the change made outside Terraform: a new agent version whose
// references point at other versions.
func (a *pinAgent) repin(b, self int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.version++
	a.b, a.self = b, self
}

// pinModel is the configuration of that agent (b null), or its state.
func pinModel(t *testing.T, shape pinShape, b types.Int64, version int64) AgentResourceModel {
	t.Helper()
	m := agentModelFor(parseAgentWithTools(t, `[]`))
	m.Multiagent = shape.model(t, b)
	if version > 0 {
		m.ID = types.StringValue("agent_1")
		m.Version = types.Int64Value(version)
		m.CreatedAt = types.StringValue("2026-01-01T00:00:00Z")
		m.UpdatedAt = types.StringValue(fmt.Sprintf("2026-01-01T00:00:0%dZ", version))
	}
	return m
}

func recordedPins(t *testing.T, private []byte) multiagentPins {
	t.Helper()
	var keys map[string][]byte
	if err := json.Unmarshal(private, &keys); err != nil {
		t.Fatalf("private state %s: %s", private, err)
	}
	var pins multiagentPins
	if err := json.Unmarshal(keys[multiagentPinsPrivateKey], &pins); err != nil {
		t.Fatalf("pins %s: %s", keys[multiagentPinsPrivateKey], err)
	}
	return pins
}

// A reference whose `version` the configuration leaves unset, pinned to
// another version outside Terraform: the refresh shows the version found, the
// plan sets the pinned version again with a warning, the update sends the
// pinned version and never the one found, and the next refresh and plan are
// clean. The resolved `self` reference, which holds no version in state, gets
// an update that sends `self` again. Covers the three reference lists.
func TestAgentResource_revertsMultiagentVersionRepin(t *testing.T) {
	t.Parallel()
	for _, shape := range pinShapes {
		t.Run(shape.name, func(t *testing.T) {
			t.Parallel()
			api := &pinAgent{shape: shape, version: 2, b: 3, self: 2}
			srv := httptest.NewServer(api)
			t.Cleanup(srv.Close)
			p := newAgentProtocol(t, &AgentResource{client: oauthtest.NewSDKClient(t, srv)})
			config := p.value(pinModel(t, shape, int64Null, 0))

			// A state written before the pins were recorded: the first refresh
			// adopts the versions it finds and plans nothing.
			state, private := p.readPrivate(p.value(pinModel(t, shape, types.Int64Value(3), 2)), nil)
			if planned, _, warnings := p.planPrivate(state, config, state, private); !planned.Equal(state) || len(warnings) != 0 {
				t.Fatalf("first plan: changes = %t, warnings = %v, want none", !planned.Equal(state), warnings)
			}

			api.repin(7, 1)
			state, private = p.readPrivate(state, private)
			if !state.Equal(p.value(pinModel(t, shape, types.Int64Value(7), 3))) {
				t.Fatalf("refreshed state does not show agent_b at the version found (7): %s", state)
			}

			planned, plannedPrivate, warnings := p.planPrivate(state, config, state, private)
			if got := p.model(planned); !got.Version.IsUnknown() || !got.UpdatedAt.IsUnknown() {
				t.Errorf("planned version = %s, updated_at = %s, want both unknown", got.Version, got.UpdatedAt)
			} else if gotB, gotSelf := pinVersionsIn(t, shape, got.Multiagent); gotB != types.Int64Value(3) || !gotSelf.IsUnknown() {
				t.Errorf("planned agent_b version = %s, self version = %s, want 3 and unknown (%s)", gotB, gotSelf, got.Multiagent)
			}
			if len(warnings) != 1 || !strings.Contains(warnings[0], "changed outside Terraform") ||
				!strings.Contains(warnings[0], `agent "agent_b" is at version 7, Terraform pinned version 3`) ||
				!strings.Contains(warnings[0], `self "agent_1" is at version 1, Terraform pinned version 2`) {
				t.Errorf("warnings = %q", warnings)
			}

			state, private = p.applyPrivate(state, config, planned, plannedPrivate)
			if len(api.updates) != 1 {
				t.Fatalf("got %d updates, want 1", len(api.updates))
			}
			body := api.updates[0]
			if !strings.Contains(body, `{"id":"agent_b","type":"agent","version":3}`) || !strings.Contains(body, `{"type":"self"}`) ||
				strings.Contains(body, `"version":7`) {
				t.Errorf("update body = %s\nwant agent_b at version 3, a literal self, and no version 7", body)
			}
			if !state.Equal(p.value(pinModel(t, shape, types.Int64Value(3), 4))) {
				t.Errorf("applied state: %s", state)
			}
			if pins := recordedPins(t, private); len(pins.Drifted) != 0 {
				t.Errorf("pins after the apply = %+v, want no drift", pins)
			}

			state, private = p.readPrivate(state, private)
			if planned, _, warnings := p.planPrivate(state, config, state, private); !planned.Equal(state) || len(warnings) != 0 {
				t.Errorf("plan after the apply: changes = %t, warnings = %v, want none", !planned.Equal(state), warnings)
			}
		})
	}
}

// pinVersionsIn returns the planned versions of the agent_b and self entries.
func pinVersionsIn(t *testing.T, shape pinShape, multiagent types.Object) (b, self types.Int64) {
	t.Helper()
	lists := multiagentReferenceLists(context.Background(), multiagent, shape.model(t, int64Null))
	if len(lists) != 1 || len(lists[0].planned) != 2 {
		t.Fatalf("reference lists of %s = %+v, want one list of two entries", multiagent, lists)
	}
	return lists[0].planned[0].Version, lists[0].planned[1].Version
}

// Only the resolved `self` reference is pinned to another version outside
// Terraform: state holds no version for it, so the plan forces the update
// that sends `self` again, with a warning.
func TestAgentResource_resendsRepinnedSelf(t *testing.T) {
	t.Parallel()
	shape := pinShapes[0]
	api := &pinAgent{shape: shape, version: 4, b: 3, self: 4}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	p := newAgentProtocol(t, &AgentResource{client: oauthtest.NewSDKClient(t, srv)})
	config := p.value(pinModel(t, shape, int64Null, 0))

	state, private := p.readPrivate(p.value(pinModel(t, shape, types.Int64Value(3), 4)), nil)
	api.repin(3, 2)
	state, private = p.readPrivate(state, private)

	planned, plannedPrivate, warnings := p.planPrivate(state, config, state, private)
	if planned.Equal(state) {
		t.Fatal("plan shows no change, want an update that sends self again")
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], `self "agent_1" is at version 2, Terraform pinned version 4`) {
		t.Errorf("warnings = %q", warnings)
	}
	state, private = p.applyPrivate(state, config, planned, plannedPrivate)
	if len(api.updates) != 1 || !strings.Contains(api.updates[0], `{"type":"self"}`) {
		t.Fatalf("updates = %q, want one sending a literal self", api.updates)
	}
	state, private = p.readPrivate(state, private)
	if planned, _, warnings := p.planPrivate(state, config, state, private); !planned.Equal(state) || len(warnings) != 0 {
		t.Errorf("plan after the apply: changes = %t, warnings = %v, want none", !planned.Equal(state), warnings)
	}
}

// A configuration that sets `version` to the one found outside Terraform
// accepts it: no warning, and one update whose only purpose is to record that
// version as the pin. Removing `version` afterwards keeps it, where the
// earlier pin would otherwise be planned back.
func TestAgentResource_configuredVersionMovesThePin(t *testing.T) {
	t.Parallel()
	shape := pinShapes[0]
	api := &pinAgent{shape: shape, version: 2, b: 3, self: 2}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	p := newAgentProtocol(t, &AgentResource{client: oauthtest.NewSDKClient(t, srv)})

	state, private := p.readPrivate(p.value(pinModel(t, shape, types.Int64Value(3), 2)), nil)
	api.repin(7, 2)
	state, private = p.readPrivate(state, private)

	accepting := p.value(pinModel(t, shape, types.Int64Value(7), 0))
	planned, plannedPrivate, warnings := p.planPrivate(state, accepting, state, private)
	if planned.Equal(state) || len(warnings) != 0 {
		t.Fatalf("plan: changes = %t, warnings = %v, want an update and no warning", !planned.Equal(state), warnings)
	}
	state, private = p.applyPrivate(state, accepting, planned, plannedPrivate)
	if len(api.updates) != 1 || !strings.Contains(api.updates[0], `{"id":"agent_b","type":"agent","version":7}`) {
		t.Fatalf("updates = %q, want agent_b at the configured version 7", api.updates)
	}
	if pins := recordedPins(t, private); pins.Pinned["agents"]["agent_b"] != 7 || len(pins.Drifted) != 0 {
		t.Errorf("pins after the apply = %+v, want agent_b pinned at 7 and no drift", pins)
	}

	state, private = p.readPrivate(state, private)
	if planned, _, warnings := p.planPrivate(state, accepting, state, private); !planned.Equal(state) || len(warnings) != 0 {
		t.Errorf("plan after the apply: changes = %t, warnings = %v, want none", !planned.Equal(state), warnings)
	}
	unset := p.value(pinModel(t, shape, int64Null, 0))
	if planned, _, warnings := p.planPrivate(state, unset, state, private); !planned.Equal(state) || len(warnings) != 0 {
		t.Errorf("plan once version is removed: changes = %t, warnings = %v, want none (agent_b stays at 7)", !planned.Equal(state), warnings)
	}
}

// A reference removed outside Terraform keeps its pin: the plan that adds it
// back sends the pinned version, where an entry sent without a version would
// take the latest one.
func TestAgentResource_readdsRemovedReferenceAtItsPin(t *testing.T) {
	t.Parallel()
	for _, shape := range pinShapes {
		t.Run(shape.name, func(t *testing.T) {
			t.Parallel()
			api := &pinAgent{shape: shape, version: 2, b: 3, self: 2}
			srv := httptest.NewServer(api)
			t.Cleanup(srv.Close)
			p := newAgentProtocol(t, &AgentResource{client: oauthtest.NewSDKClient(t, srv)})
			config := p.value(pinModel(t, shape, int64Null, 0))

			state, private := p.readPrivate(p.value(pinModel(t, shape, types.Int64Value(3), 2)), nil)
			api.repin(0, 2)
			state, private = p.readPrivate(state, private)

			// Terraform proposes the configured list, agent_b's version null.
			proposed := p.model(state)
			proposed.Multiagent = shape.model(t, int64Null)
			planned, plannedPrivate, _ := p.planPrivate(state, config, p.value(proposed), private)
			if gotB, _ := pinVersionsIn(t, shape, p.model(planned).Multiagent); gotB != types.Int64Value(3) {
				t.Fatalf("planned agent_b version = %s, want the pinned 3", gotB)
			}
			p.applyPrivate(state, config, planned, plannedPrivate)
			if len(api.updates) != 1 || !strings.Contains(api.updates[0], `{"id":"agent_b","type":"agent","version":3}`) {
				t.Fatalf("updates = %q, want agent_b sent at the pinned version 3", api.updates)
			}
		})
	}
}

// A write does not pin the reference to the agent's own ID: the next Read
// adopts the version reads return for it.
func TestRecordMultiagentPins_leavesTheOwnReferenceToRead(t *testing.T) {
	t.Parallel()
	shape := pinShapes[0]
	api := &pinAgent{shape: shape, version: 2, b: 3, self: 2}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	p := newAgentProtocol(t, &AgentResource{client: oauthtest.NewSDKClient(t, srv)})

	state, private := p.readPrivate(p.value(pinModel(t, shape, types.Int64Value(3), 2)), nil)
	renamed := pinModel(t, shape, int64Null, 0)
	renamed.Name = types.StringValue("renamed")
	proposed := p.model(state)
	proposed.Name = renamed.Name
	planned, plannedPrivate, _ := p.planPrivate(state, p.value(renamed), p.value(proposed), private)
	state, private = p.applyPrivate(state, p.value(renamed), planned, plannedPrivate)
	if pins := recordedPins(t, private); !reflect.DeepEqual(pins.Pinned, pinVersions{"agents": {"agent_b": 3}}) {
		t.Errorf("pins after the update = %+v, want agent_b alone", pins.Pinned)
	}
	_, private = p.readPrivate(state, private)
	if pins := recordedPins(t, private); !reflect.DeepEqual(pins.Pinned, pinVersions{"agents": {"agent_b": 3, "agent_1": 3}}) {
		t.Errorf("pins after the refresh = %+v, want the own reference adopted at version 3", pins.Pinned)
	}
}

// A record that does not decode is ignored with a warning, never an error:
// the refresh replaces it and the plan goes through.
func TestAgentResource_unreadablePinsAreReplaced(t *testing.T) {
	t.Parallel()
	shape := pinShapes[0]
	api := &pinAgent{shape: shape, version: 2, b: 3, self: 2}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	p := newAgentProtocol(t, &AgentResource{client: oauthtest.NewSDKClient(t, srv)})
	config := p.value(pinModel(t, shape, int64Null, 0))
	state := p.value(pinModel(t, shape, types.Int64Value(3), 2))

	broken, err := json.Marshal(map[string][]byte{multiagentPinsPrivateKey: []byte(`{"pinned":["not","a","map"]}`)})
	if err != nil {
		t.Fatal(err)
	}
	planned, _, warnings := p.planPrivate(state, config, state, broken)
	if !planned.Equal(state) || len(warnings) != 1 || !strings.Contains(warnings[0], "Unreadable Multiagent Reference Versions") {
		t.Errorf("plan: changes = %t, warnings = %q, want no change and the unreadable-record warning", !planned.Equal(state), warnings)
	}
	_, private := p.readPrivate(state, broken)
	if pins := recordedPins(t, private); !reflect.DeepEqual(pins.Pinned, pinVersions{"agents": {"agent_b": 3, "agent_1": 2}}) {
		t.Errorf("pins after the refresh = %+v, want the versions the API holds", pins.Pinned)
	}
}
