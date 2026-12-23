package noderings

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

const dnsPoolDetailJSON = `{"pool":{"id":"pool-1","zoneId":"zone-1","zoneName":"example.com","name":"app","fqdn":"app.example.com",
"type":"A","ttl":60,"holdSeconds":300,"enabled":true,"mode":"failover","allDown":"keep","status":"failover",
"published":["203.0.113.11"],"publishedAt":"2026-12-23T01:02:03Z","createTime":"2026-12-22T00:00:00Z",
"endpoints":[
 {"id":"ep-1","address":"203.0.113.10","label":"primary","priority":1,"weight":1,"monitorId":"mon-1","monitorState":"down","healthy":false,"serving":false},
 {"id":"ep-2","address":"203.0.113.11","label":"backup","priority":2,"weight":1,"healthy":true,"serving":true}]},
"events":[{"id":"ev-1","kind":"failover","fromAnswers":["203.0.113.10"],"toAnswers":["203.0.113.11"],"detail":"primary is down","createTime":"2026-12-23T01:02:03Z"}],
"plan":{"tier":"customer","maxPools":10,"maxEndpoints":8,"minTtl":30,"maxTtl":300}}`

func TestDNSPoolListAvailability(t *testing.T) {
	c, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int32) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/dns/pools" {
			t.Errorf("sent %s %s", r.Method, r.URL.Path)
		}
		if n == 1 {
			if r.URL.RawQuery != "" {
				t.Errorf("query %q without parameters", r.URL.RawQuery)
			}
			// DNS Failover is in early access: an organization it is not open to gets this.
			writeJSON(w, 200, `{"available":false}`)
			return
		}
		if got := r.URL.Query().Get("zoneId"); got != "zone-1" {
			t.Errorf("zoneId %q", got)
		}
		writeJSON(w, 200, `{"available":true,"plan":{"tier":"free","maxPools":1,"maxEndpoints":2,"minTtl":60,"maxTtl":300},"pools":[{"id":"pool-1","fqdn":"app.example.com","status":"healthy"}]}`)
	})
	closed, err := c.DNSFailover.ListDNSPools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Available || closed.Plan != nil || len(closed.Pools) != 0 {
		t.Errorf("closed list %+v", closed)
	}
	open, err := c.DNSFailover.ListDNSPools(context.Background(), &ListDNSPoolsParams{ZoneID: "zone-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !open.Available || open.Plan.MaxPools != 1 || open.Plan.MinTTL != 60 || len(open.Pools) != 1 || open.Pools[0].Status != "healthy" {
		t.Errorf("open list %+v", open)
	}
}

func TestDNSPoolCreateAndGet(t *testing.T) {
	var body map[string]any
	c, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int32) {
		switch n {
		case 1:
			if r.Method != http.MethodPost || r.URL.Path != "/v1/dns/pools" {
				t.Errorf("sent %s %s", r.Method, r.URL.Path)
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
		case 2:
			if r.Method != http.MethodGet || r.URL.Path != "/v1/dns/pools/pool-1" {
				t.Errorf("sent %s %s", r.Method, r.URL.Path)
			}
		}
		writeJSON(w, 200, dnsPoolDetailJSON)
	})
	created, err := c.DNSFailover.CreateDNSPool(context.Background(), &CreateDNSPoolRequest{
		ZoneID: "zone-1", Name: "app", Type: "A", TTL: 60,
		Endpoints: []DNSPoolEndpoint{
			{Address: "203.0.113.10", Label: "primary", Priority: 1, MonitorID: "mon-1"},
			{Address: "203.0.113.11", Label: "backup", Priority: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Pool.ID != "pool-1" || created.Pool.TTL != 60 {
		t.Errorf("created %+v", created.Pool)
	}
	if body["zoneId"] != "zone-1" || body["type"] != "A" || body["ttl"].(float64) != 60 {
		t.Errorf("body %v", body)
	}
	for _, unset := range []string{"mode", "allDown", "fallback", "holdSeconds", "channelIds"} {
		if _, ok := body[unset]; ok {
			t.Errorf("unset field %s was sent", unset)
		}
	}
	eps := body["endpoints"].([]any)
	first := eps[0].(map[string]any)
	if len(eps) != 2 || first["address"] != "203.0.113.10" || first["monitorId"] != "mon-1" || first["priority"].(float64) != 1 {
		t.Errorf("endpoints %v", eps)
	}
	// Read-only state and unset options stay out of the request.
	for _, unset := range []string{"id", "healthy", "serving", "drained", "weight", "region"} {
		if _, ok := first[unset]; ok {
			t.Errorf("unset endpoint field %s was sent", unset)
		}
	}

	got, err := c.DNSFailover.GetDNSPool(context.Background(), "pool-1")
	if err != nil {
		t.Fatal(err)
	}
	p := got.Pool
	if p.FQDN != "app.example.com" || p.Status != "failover" || !p.Enabled || p.Locked || len(p.Published) != 1 || p.Published[0] != "203.0.113.11" {
		t.Errorf("pool %+v", p)
	}
	if p.PublishedAt == nil || p.PublishedAt.UTC().Hour() != 1 {
		t.Errorf("publishedAt %v", p.PublishedAt)
	}
	if len(p.Endpoints) != 2 || p.Endpoints[0].MonitorState != "down" || *p.Endpoints[0].Healthy || !*p.Endpoints[1].Serving {
		t.Errorf("endpoints %+v", p.Endpoints)
	}
	if len(got.Events) != 1 || got.Events[0].Kind != "failover" || got.Events[0].ToAnswers[0] != "203.0.113.11" {
		t.Errorf("events %+v", got.Events)
	}
	if got.Plan.Tier != "customer" || got.Plan.MaxTTL != 300 {
		t.Errorf("plan %+v", got.Plan)
	}
}

// An update replaces the pool's settings and its endpoint list, so false
// values that matter (enabled, drained) must reach the API.
func TestDNSPoolUpdateSendsTheWholePool(t *testing.T) {
	var body map[string]any
	c, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int32) {
		if r.Method != http.MethodPut || r.URL.Path != "/v1/dns/pools/pool-1" {
			t.Errorf("sent %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		writeJSON(w, 200, dnsPoolDetailJSON)
	})
	_, err := c.DNSFailover.UpdateDNSPool(context.Background(), "pool-1", &UpdateDNSPoolBody{
		TTL: 120, HoldSeconds: 60, Enabled: Ptr(false), Locked: Ptr(true), ForcedEndpointID: "ep-2",
		Mode: "geo", AllDown: "fallback", Fallback: "203.0.113.99", ChannelIDs: []string{"ch-1"},
		Endpoints: []DNSPoolEndpoint{
			{ID: "ep-1", Address: "203.0.113.10", Priority: 1, Weight: 10, Region: "EU", Drained: Ptr(true)},
			{ID: "ep-2", Address: "203.0.113.11", Priority: 1, Weight: 1, Drained: Ptr(false)},
			{Address: "203.0.113.12", Priority: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if body["enabled"] != false || body["locked"] != true || body["forcedEndpointId"] != "ep-2" {
		t.Errorf("switches %v", body)
	}
	if body["ttl"].(float64) != 120 || body["holdSeconds"].(float64) != 60 || body["mode"] != "geo" || body["allDown"] != "fallback" || body["fallback"] != "203.0.113.99" {
		t.Errorf("settings %v", body)
	}
	if _, ok := body["id"]; ok {
		t.Error("the pool ID belongs in the path, not the body")
	}
	eps := body["endpoints"].([]any)
	if len(eps) != 3 {
		t.Fatalf("endpoints %v", eps)
	}
	a, b, added := eps[0].(map[string]any), eps[1].(map[string]any), eps[2].(map[string]any)
	if a["id"] != "ep-1" || a["drained"] != true || a["region"] != "EU" || a["weight"].(float64) != 10 {
		t.Errorf("first endpoint %v", a)
	}
	if v, ok := b["drained"]; !ok || v != false {
		t.Errorf("drained=false was not sent: %v", b)
	}
	if _, ok := added["id"]; ok {
		t.Errorf("a new endpoint has no ID: %v", added)
	}
}

func TestDNSPoolDelete(t *testing.T) {
	c, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int32) {
		if r.Method != http.MethodDelete || r.URL.Path != "/v1/dns/pools/pool-1" {
			t.Errorf("sent %s %s", r.Method, r.URL.Path)
		}
		switch n {
		case 1:
			if r.URL.RawQuery != "" {
				t.Errorf("query %q: the record must stay by default", r.URL.RawQuery)
			}
		case 2:
			if got := r.URL.Query().Get("deleteRecord"); got != "true" {
				t.Errorf("deleteRecord %q", got)
			}
		case 3:
			writeJSON(w, 404, `{"code":5,"message":"Pool was not found."}`)
			return
		}
		writeJSON(w, 200, `{"success":true}`)
	})
	ctx := context.Background()
	if _, err := c.DNSFailover.DeleteDNSPool(ctx, "pool-1", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DNSFailover.DeleteDNSPool(ctx, "pool-1", &DeleteDNSPoolParams{DeleteRecord: Ptr(true)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DNSFailover.DeleteDNSPool(ctx, "pool-1", nil); !IsNotFound(err) {
		t.Errorf("want not found, got %v", err)
	}
}

// Without access the API answers 403 to everything but the list.
func TestDNSPoolNotAvailable(t *testing.T) {
	c, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int32) {
		writeJSON(w, 403, `{"code":7,"message":"DNS Failover is not available for this organization yet."}`)
	})
	_, err := c.DNSFailover.CreateDNSPool(context.Background(), &CreateDNSPoolRequest{ZoneID: "zone-1", Name: "app", Type: "A"})
	if !IsPermissionDenied(err) {
		t.Errorf("want permission denied, got %v", err)
	}
}
