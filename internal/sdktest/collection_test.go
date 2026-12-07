// Copyright (c) Ippon
// SPDX-License-Identifier: MPL-2.0

package sdktest

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// newThingsAPI serves a CRUD API of "things" and of their "parts", a child
// collection addressed under its parent.
func newThingsAPI(tb testing.TB, mode UpdateMode) (*Server, *Collection, *Collection) {
	tb.Helper()
	s := NewServer(tb)
	things := s.NewCollection("thing_")
	things.HandleCreate("POST /v1/things")
	things.HandleGet("GET /v1/things/{id}")
	things.HandleUpdate("POST /v1/things/{id}", mode)
	things.HandleDelete("DELETE /v1/things/{id}", "thing_deleted")
	things.HandleArchive("POST /v1/things/{id}/archive")
	things.HandleList("GET /v1/things", PageToken, 2, func(r *http.Request, o map[string]any) bool {
		return r.URL.Query().Get("color") == "" || o["color"] == r.URL.Query().Get("color")
	})
	parts := s.NewCollection("part_").KeyedBy("name")
	parts.HandleCreate("POST /v1/things/{thing_id}/parts")
	parts.HandleGet("GET /v1/things/{thing_id}/parts/{name}")
	parts.HandleList("GET /v1/things/{thing_id}/parts", AfterID, 0, nil)
	return s, things, parts
}

func TestCollectionCRUDOverHTTP(t *testing.T) {
	s, things, _ := newThingsAPI(t, Patch)
	c := NewAPIKeyClient(t, s.Server, option.WithMaxRetries(0))
	ctx := context.Background()

	var created map[string]any
	if err := c.Post(ctx, "/v1/things", map[string]any{"name": "a", "metadata": map[string]any{"k1": "v1", "k2": "v2"}}, &created); err != nil {
		t.Fatal(err)
	}
	want := `{"id":"thing_000000000000000000000001","name":"a","metadata":{"k1":"v1","k2":"v2"},
		"created_at":"2026-01-01T00:00:01Z","updated_at":"2026-01-01T00:00:01Z"}`
	if diff := JSONDiff(render(created), want); diff != "" {
		t.Errorf("created:\n%s", diff)
	}
	id := created["id"].(string)

	var updated map[string]any
	if err := c.Post(ctx, "/v1/things/"+id, map[string]any{"metadata": map[string]any{"k1": nil, "k3": "v3"}, "name": nil}, &updated); err != nil {
		t.Fatal(err)
	}
	want = `{"id":"thing_000000000000000000000001","name":null,"metadata":{"k2":"v2","k3":"v3"},
		"created_at":"2026-01-01T00:00:01Z","updated_at":"2026-01-01T00:00:02Z"}`
	if diff := JSONDiff(render(updated), want); diff != "" {
		t.Errorf("patched:\n%s", diff)
	}

	var archived map[string]any
	if err := c.Post(ctx, "/v1/things/"+id+"/archive", nil, &archived); err != nil {
		t.Fatal(err)
	}
	if archived["archived_at"] != "2026-01-01T00:00:03Z" {
		t.Errorf("archived %v", archived)
	}
	// Archiving again keeps the first timestamp.
	if again, _ := things.Archive(id); again["archived_at"] != "2026-01-01T00:00:03Z" {
		t.Errorf("archived twice: %v", again)
	}

	var got map[string]any
	if err := c.Get(ctx, "/v1/things/"+id, nil, &got); err != nil || got["archived_at"] == nil {
		t.Errorf("get: %v %v", got, err)
	}
	var deleted map[string]any
	if err := c.Delete(ctx, "/v1/things/"+id, nil, &deleted); err != nil {
		t.Fatal(err)
	}
	if diff := JSONDiff(render(deleted), `{"id":"thing_000000000000000000000001","type":"thing_deleted"}`); diff != "" {
		t.Error(diff)
	}
	for _, call := range []func() error{
		func() error { return c.Get(ctx, "/v1/things/"+id, nil, nil) },
		func() error { return c.Post(ctx, "/v1/things/"+id, map[string]any{}, nil) },
		func() error { return c.Delete(ctx, "/v1/things/"+id, nil, nil) },
		func() error { return c.Post(ctx, "/v1/things/"+id+"/archive", nil, nil) },
	} {
		var apiErr *anthropic.Error
		if err := call(); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.Type() != "not_found_error" {
			t.Errorf("after delete: %v, want a 404 not_found_error", err)
		}
	}
	if things.Len() != 0 || things.Has(id) {
		t.Error("the collection still holds the deleted thing")
	}
}

func TestCollectionUpdateModes(t *testing.T) {
	// model stands for any object the reference does not call a patch: the
	// agents API replaces it as a whole, so an omitted inference_geo is
	// cleared in every mode.
	for _, tc := range []struct {
		mode UpdateMode
		want string
	}{
		{Replace, `{"id":"x","name":"b","metadata":{"k1":null,"k3":""},"model":{"id":"m2"},"updated_at":"2026-01-01T00:00:01Z"}`},
		{Patch, `{"id":"x","name":"b","metadata":{"k2":"v2","k3":""},"model":{"id":"m2"},"updated_at":"2026-01-01T00:00:01Z"}`},
		{PatchNullOrEmpty, `{"id":"x","name":"b","metadata":{"k2":"v2"},"model":{"id":"m2"},"updated_at":"2026-01-01T00:00:01Z"}`},
	} {
		s := NewServer(t)
		c := s.NewCollection("x_")
		c.Put(map[string]any{"id": "x", "name": "a", "metadata": map[string]any{"k1": "v1", "k2": "v2"}, "model": map[string]any{"id": "m1", "inference_geo": "us"}})
		got, ok := c.Update("x", map[string]any{"name": "b", "metadata": map[string]any{"k1": nil, "k3": ""}, "model": map[string]any{"id": "m2"}}, tc.mode)
		if !ok {
			t.Fatal("update of a stored object failed")
		}
		if diff := JSONDiff(render(got), tc.want); diff != "" {
			t.Errorf("mode %d:\n%s", tc.mode, diff)
		}
		if _, ok := c.Update("missing", nil, tc.mode); ok {
			t.Error("update of a missing object succeeded")
		}
	}
	// A patch on a field that was not a map starts from an empty one.
	s := NewServer(t)
	c := s.NewCollection("x_")
	c.Put(map[string]any{"id": "x"})
	got, _ := c.Update("x", map[string]any{"metadata": map[string]any{"k": "v", "gone": nil}}, Patch)
	if diff := JSONDiff(render(got), `{"id":"x","metadata":{"k":"v"},"updated_at":"2026-01-01T00:00:01Z"}`); diff != "" {
		t.Error(diff)
	}
	if _, ok := c.Archive("missing"); ok {
		t.Error("archive of a missing object succeeded")
	}
}

func TestCollectionPatchMaps(t *testing.T) {
	stored := map[string]any{"id": "x", "metadata": map[string]any{"k1": "v1"}, "tags": map[string]any{"t1": "a", "t2": "b"}}
	body := map[string]any{"metadata": map[string]any{"k2": "v2"}, "tags": map[string]any{"t1": nil, "t3": "c"}}
	for _, tc := range []struct {
		name   string
		fields []string
		want   string
	}{
		// The fields named merge; metadata, no longer named, is replaced.
		{"tags", []string{"tags"}, `{"id":"x","metadata":{"k2":"v2"},"tags":{"t2":"b","t3":"c"},"updated_at":"2026-01-01T00:00:01Z"}`},
		{"none", nil, `{"id":"x","metadata":{"k2":"v2"},"tags":{"t1":null,"t3":"c"},"updated_at":"2026-01-01T00:00:01Z"}`},
	} {
		s := NewServer(t)
		c := s.NewCollection("x_").PatchMaps(tc.fields...)
		c.Put(stored)
		got, _ := c.Update("x", body, Patch)
		if diff := JSONDiff(render(got), tc.want); diff != "" {
			t.Errorf("PatchMaps(%s):\n%s", tc.name, diff)
		}
	}
}

func TestCollectionChildrenAndListing(t *testing.T) {
	s, things, parts := newThingsAPI(t, Replace)
	c := NewAPIKeyClient(t, s.Server, option.WithMaxRetries(0))
	ctx := context.Background()
	for _, color := range []string{"red", "blue", "red", "red"} {
		things.Create(map[string]any{"color": color})
	}
	if err := c.Post(ctx, "/v1/things/thing_000000000000000000000001/parts", map[string]any{"name": "wheel"}, nil); err != nil {
		t.Fatal(err)
	}
	parts.Create(map[string]any{"name": "door", "thing_id": "thing_000000000000000000000002"})

	// A child is found under its parent only.
	if err := c.Get(ctx, "/v1/things/thing_000000000000000000000001/parts/wheel", nil, nil); err != nil {
		t.Errorf("own part: %v", err)
	}
	if err := c.Get(ctx, "/v1/things/thing_000000000000000000000002/parts/wheel", nil, nil); err == nil {
		t.Error("a part was found under another thing")
	}
	var list struct {
		Data []map[string]any `json:"data"`
	}
	if err := c.Get(ctx, "/v1/things/thing_000000000000000000000002/parts", nil, &list); err != nil || len(list.Data) != 1 || list.Data[0]["name"] != "door" {
		t.Errorf("parts of thing 2: %v %v", list.Data, err)
	}

	// Filtered pages; deleting while walking does not skip anything.
	var red []string
	page := func(query string) (ids []string, next string) {
		var p struct {
			Data     []map[string]any `json:"data"`
			NextPage *string          `json:"next_page"`
		}
		if err := c.Get(ctx, "/v1/things"+query, nil, &p); err != nil {
			t.Fatal(err)
		}
		for _, o := range p.Data {
			ids = append(ids, o["id"].(string))
		}
		if p.NextPage != nil {
			next = *p.NextPage
		}
		return ids, next
	}
	ids, next := page("?color=red")
	red = append(red, ids...)
	for _, id := range ids {
		things.Delete(id)
	}
	ids, last := page("?color=red&page=" + next)
	red = append(red, ids...)
	if strings.Join(red, ",") != "thing_000000000000000000000001,thing_000000000000000000000003,thing_000000000000000000000004" || last != "" {
		t.Errorf("red things %q (next %q)", red, last)
	}
	if got := things.List(nil); len(got) != 2 {
		t.Errorf("List(nil) = %v", got)
	}
}

func TestCollectionKeyCreatedAgain(t *testing.T) {
	// A delete behind Terraform's back, then an apply, creates an object
	// under a key used before: it is a new object, with an id no other one
	// has, listed last, and the walk still lists every object once.
	s, _, parts := newThingsAPI(t, Replace)
	c := NewAPIKeyClient(t, s.Server, option.WithMaxRetries(0))
	ctx := context.Background()
	const thing = "thing_000000000000000000000001"
	ids := map[any]bool{}
	create := func(name string) {
		ids[parts.Create(map[string]any{"name": name, "thing_id": thing})["id"]] = true
	}
	create("wheel")
	create("door")
	parts.Delete("wheel")
	create("wheel")
	create("seat")
	if len(ids) != 4 {
		t.Errorf("4 objects created, %d ids: %v", len(ids), ids)
	}

	var names []string
	for after := ""; ; {
		var p struct {
			Data    []map[string]any `json:"data"`
			HasMore bool             `json:"has_more"`
			LastID  string           `json:"last_id"`
		}
		query := "?limit=1"
		if after != "" {
			query += "&after_id=" + after
		}
		if err := c.Get(ctx, "/v1/things/"+thing+"/parts"+query, nil, &p); err != nil {
			t.Fatal(err)
		}
		for _, o := range p.Data {
			names = append(names, o["name"].(string))
		}
		if !p.HasMore {
			break
		}
		after = p.LastID
	}
	if got := strings.Join(names, ","); got != "door,wheel,seat" {
		t.Errorf("parts listed %q, want door,wheel,seat", got)
	}
}

// One object per key, whatever its parent: a second parent's child with the
// key of a live one fails the test instead of silently replacing it.
func TestCollectionKeyOfAnotherObject(t *testing.T) {
	tb := newRecorderTB(t)
	_, things, parts := newThingsAPI(tb, Replace)
	a := things.Create(map[string]any{"name": "a"})["id"]
	b := things.Create(map[string]any{"name": "b"})["id"]
	first := parts.Create(map[string]any{"thing_id": a, "name": "wheel"})
	if errs := tb.failures(); len(errs) != 0 {
		t.Fatalf("a first object under a key: %v", errs)
	}

	// The same object stored again, and the key reused once it is deleted.
	parts.Put(first)
	parts.Delete("wheel")
	parts.Create(map[string]any{"thing_id": a, "name": "wheel"})
	if errs := tb.failures(); len(errs) != 0 {
		t.Fatalf("the object stored again, then its key reused after a delete: %v", errs)
	}

	parts.Create(map[string]any{"thing_id": b, "name": "wheel"})
	errs := tb.failures()
	if len(errs) != 1 || !strings.Contains(errs[0], `under name "wheel" replaces part_`) {
		t.Errorf("a second object under a live key: %q, want one failure naming the key", errs)
	}
}

func TestCollectionCreateSkipsSeededIDs(t *testing.T) {
	// A seed whose id has the shape Create generates is not overwritten by
	// the next Create.
	s := NewServer(t)
	c := s.NewCollection("x_")
	seed := map[string]any{"id": "x_000000000000000000000002", "name": "seed"}
	c.Put(seed)
	a, b := c.Create(map[string]any{}), c.Create(map[string]any{})
	if a["id"] == seed["id"] || b["id"] == seed["id"] || a["id"] == b["id"] {
		t.Errorf("ids %v and %v next to the seed's %v", a["id"], b["id"], seed["id"])
	}
	if got, _ := c.Get("x_000000000000000000000002"); got["name"] != "seed" || c.Len() != 3 {
		t.Errorf("seed now %v, %d objects", got, c.Len())
	}
}

func TestCollectionHandlerErrors(t *testing.T) {
	rec := newRecorderTB(t)
	s := NewServer(rec)
	c := s.NewCollection("x_")
	c.HandleCreate("POST /v1/x")
	c.HandleUpdate("POST /v1/x/{id}", Replace)
	c.HandleGet("GET /v1/nowildcard")
	c.Put(map[string]any{"id": "x1"})
	client := NewAPIKeyClient(t, s.Server, option.WithMaxRetries(0))
	ctx := context.Background()

	for _, path := range []string{"/v1/x", "/v1/x/x1"} {
		if err := client.Post(ctx, path, []any{"not", "an", "object"}, nil); err == nil {
			t.Errorf("POST %s with an array succeeded", path)
		}
		expectFailure(t, rec, "body is not a JSON object")
	}
	if err := client.Get(ctx, "/v1/nowildcard", nil, nil); err == nil {
		t.Error("GET on a route without wildcard succeeded")
	}
	expectFailure(t, rec, "has no wildcard")
}

func TestDeepCopyPanicsOnNonJSON(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("deepCopy accepted a channel")
		}
	}()
	deepCopy(map[string]any{"c": make(chan int)})
}
