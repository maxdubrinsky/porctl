package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func webhookTestBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("body not JSON object: %v", err)
	}
	return m
}

func TestWebhookCreate(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/create" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, webhookTestBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","endpoint":{"id":42,"url":"https://example.com/porkbun/webhook","secret":"s3cr3t","events":["domain.registered","dns.*"],"status":"ACTIVE","consecutiveFailures":0,"lastSuccessDate":null,"lastFailureDate":null,"lastError":null,"createDate":"2026-06-17 12:00:00"}}`)
	})

	ep, err := c.Webhook.Create(context.Background(), WebhookCreateInput{
		URL:    "https://example.com/porkbun/webhook",
		Events: []string{"domain.registered", "dns.*"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 {
		t.Fatalf("requests = %d, want 1", len(bodies))
	}
	b := bodies[0]
	if b["url"] != "https://example.com/porkbun/webhook" {
		t.Errorf("url = %v", b["url"])
	}
	events, ok := b["events"].([]any)
	if !ok || len(events) != 2 || events[0] != "domain.registered" || events[1] != "dns.*" {
		t.Errorf("events = %v", b["events"])
	}
	if ep.ID != 42 || ep.URL != "https://example.com/porkbun/webhook" || ep.Secret != "s3cr3t" || ep.Status != "ACTIVE" {
		t.Errorf("endpoint = %+v", ep)
	}
	if len(ep.Events) != 2 || ep.Events[1] != "dns.*" || ep.CreateDate != "2026-06-17 12:00:00" {
		t.Errorf("endpoint events/date = %+v", ep)
	}
	if ep.LastSuccessDate != "" || ep.LastError != "" {
		t.Errorf("nullable fields should decode empty: %+v", ep)
	}

	if _, err := c.Webhook.Create(context.Background(), WebhookCreateInput{URL: "https://example.com/all"}); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	if _, ok := bodies[1]["events"]; ok {
		t.Errorf("events should be omitted when empty: %v", bodies[1])
	}
}

func TestWebhookList(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/list" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","endpoints":[
			{"id":42,"url":"https://example.com/hook","secret":"sec-1","events":["*"],"status":"ACTIVE","consecutiveFailures":0,"lastSuccessDate":"2026-06-17 18:30:00","lastFailureDate":null,"lastError":null,"createDate":"2026-06-17 12:00:00"},
			{"id":43,"url":"https://example.com/hook2","events":["dns.*"],"status":"DISABLED","consecutiveFailures":20,"lastSuccessDate":null,"lastFailureDate":"2026-06-18 01:00:00","lastError":"connection refused","createDate":"2026-06-16 10:00:00"}
		]}`)
	})

	endpoints, err := c.Webhook.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(endpoints) != 2 {
		t.Fatalf("endpoints = %+v", endpoints)
	}
	if endpoints[0].ID != 42 || endpoints[0].Secret != "sec-1" || endpoints[0].LastSuccessDate != "2026-06-17 18:30:00" || endpoints[0].Status != "ACTIVE" {
		t.Errorf("endpoints[0] = %+v", endpoints[0])
	}
	e := endpoints[1]
	if e.ID != 43 || e.Secret != "" || e.Status != "DISABLED" || e.ConsecutiveFailures != 20 || e.LastError != "connection refused" || e.LastFailureDate != "2026-06-18 01:00:00" {
		t.Errorf("endpoints[1] = %+v", e)
	}
	if len(e.Events) != 1 || e.Events[0] != "dns.*" {
		t.Errorf("endpoints[1].Events = %v", e.Events)
	}
}

func TestWebhookGet(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/get/42" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, `{"status":"SUCCESS","endpoint":{"id":42,"url":"https://example.com/hook","events":["*"],"status":"ACTIVE","consecutiveFailures":2,"lastError":"timeout","createDate":"2026-06-17 12:00:00"}}`)
	})

	ep, err := c.Webhook.Get(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if ep.ID != 42 || ep.URL != "https://example.com/hook" || ep.Status != "ACTIVE" || ep.ConsecutiveFailures != 2 || ep.LastError != "timeout" {
		t.Errorf("endpoint = %+v", ep)
	}
	if ep.Secret != "" {
		t.Errorf("secret should be empty when omitted: %q", ep.Secret)
	}
}

func TestWebhookUpdate(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/update" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","endpoint":{"id":42,"url":"https://example.com/hook-v2","events":["dns.*"],"status":"ACTIVE","consecutiveFailures":0,"createDate":"2026-06-17 12:00:00"}}`)
	})

	ep, err := c.Webhook.Update(context.Background(), 42, WebhookUpdateInput{
		URL:    "https://example.com/hook-v2",
		Events: []string{"dns.*"},
		Status: "ACTIVE",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(42) || got["url"] != "https://example.com/hook-v2" || got["status"] != "ACTIVE" {
		t.Errorf("body = %v", got)
	}
	events, ok := got["events"].([]any)
	if !ok || len(events) != 1 || events[0] != "dns.*" {
		t.Errorf("events = %v", got["events"])
	}
	if ep.ID != 42 || ep.URL != "https://example.com/hook-v2" || ep.Status != "ACTIVE" || len(ep.Events) != 1 {
		t.Errorf("endpoint = %+v", ep)
	}
}

func TestWebhookDelete(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/delete" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","message":"Webhook endpoint deleted."}`)
	})

	if err := c.Webhook.Delete(context.Background(), 42); err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(42) {
		t.Errorf("body = %v", got)
	}
}

func TestWebhookRotateSecret(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/rotateSecret" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","endpoint":{"id":42,"url":"https://example.com/hook","secret":"new-secret","events":["*"],"status":"ACTIVE","consecutiveFailures":0,"createDate":"2026-06-17 12:00:00"}}`)
	})

	ep, err := c.Webhook.RotateSecret(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(42) {
		t.Errorf("body = %v", got)
	}
	if ep.ID != 42 || ep.Secret != "new-secret" {
		t.Errorf("endpoint = %+v", ep)
	}
}

func TestWebhookTest(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/test" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","eventId":"018f9c2a-7b3e-7c41-9b8a-2f1e6d4c5a90","message":"Test event queued."}`)
	})

	res, err := c.Webhook.Test(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(42) {
		t.Errorf("body = %v", got)
	}
	if res.EventID != "018f9c2a-7b3e-7c41-9b8a-2f1e6d4c5a90" || res.Message != "Test event queued." {
		t.Errorf("result = %+v", res)
	}
}

func TestWebhookResend(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/resend" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","delivery":{"id":9002,"endpointId":42,"eventType":"domain.renewed","eventId":"018f9c2a-7b3e-7c41-9b8a-2f1e6d4c5a90","status":"PENDING","attempts":0,"maxAttempts":6,"httpStatus":null,"lastError":null,"nextAttemptAt":"2026-06-17 18:31:00","createDate":"2026-06-17 18:30:30","deliveredDate":null},"message":"Delivery re-queued."}`)
	})

	res, err := c.Webhook.Resend(context.Background(), 9001)
	if err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(9001) {
		t.Errorf("body = %v", got)
	}
	if res.Delivery == nil || res.Delivery.ID != 9002 || res.Delivery.EndpointID != 42 || res.Delivery.Status != "PENDING" || res.Delivery.EventID != "018f9c2a-7b3e-7c41-9b8a-2f1e6d4c5a90" {
		t.Errorf("delivery = %+v", res.Delivery)
	}
	if res.Message != "Delivery re-queued." {
		t.Errorf("message = %q", res.Message)
	}
}

func TestWebhookDeliveries(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/deliveries" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, webhookTestBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","deliveries":[
			{"id":9001,"endpointId":42,"eventType":"domain.renewed","eventId":"evt-1","status":"DELIVERED","attempts":1,"maxAttempts":6,"httpStatus":200,"lastError":null,"nextAttemptAt":"","createDate":"2026-06-17 18:30:00","deliveredDate":"2026-06-17 18:30:02"},
			{"id":9000,"endpointId":42,"eventType":"dns.record.created","eventId":"evt-0","status":"FAILED","attempts":6,"maxAttempts":6,"httpStatus":null,"lastError":"connection refused","nextAttemptAt":"","createDate":"2026-06-17 18:00:00","deliveredDate":null}
		],"total":128,"start":10,"limit":20,"message":"Delivery history is retained for about 30 days."}`)
	})

	res, err := c.Webhook.Deliveries(context.Background(), WebhookDeliveriesInput{
		EndpointID: 42,
		Status:     "FAILED",
		Start:      10,
		Limit:      20,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 {
		t.Fatalf("requests = %d, want 1", len(bodies))
	}
	b := bodies[0]
	if b["endpointId"] != float64(42) || b["status"] != "FAILED" || b["start"] != float64(10) || b["limit"] != float64(20) {
		t.Errorf("body = %v", b)
	}
	if res.Total != 128 || res.Start != 10 || res.Limit != 20 || len(res.Deliveries) != 2 {
		t.Fatalf("result = %+v", res)
	}
	if res.Message != "Delivery history is retained for about 30 days." {
		t.Errorf("message = %q", res.Message)
	}
	d := res.Deliveries[0]
	if d.ID != 9001 || d.EndpointID != 42 || d.EventType != "domain.renewed" || d.Status != "DELIVERED" || d.Attempts != 1 || d.MaxAttempts != 6 || d.HTTPStatus != 200 || d.DeliveredDate != "2026-06-17 18:30:02" {
		t.Errorf("deliveries[0] = %+v", d)
	}
	if d.Payload != nil {
		t.Errorf("list payload should be absent: %+v", d.Payload)
	}
	failed := res.Deliveries[1]
	if failed.HTTPStatus != 0 || failed.LastError != "connection refused" || failed.DeliveredDate != "" {
		t.Errorf("deliveries[1] = %+v", failed)
	}

	if _, err := c.Webhook.Deliveries(context.Background(), WebhookDeliveriesInput{}); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	for _, key := range []string{"endpointId", "status", "start", "limit"} {
		if _, ok := bodies[1][key]; ok {
			t.Errorf("%s should be omitted when unset: %v", key, bodies[1])
		}
	}
}

func TestWebhookDelivery(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/delivery/9001" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","delivery":{"id":9001,"endpointId":42,"eventType":"domain.expiring","eventId":"evt-9","status":"DELIVERED","attempts":1,"maxAttempts":6,"httpStatus":200,"lastError":null,"nextAttemptAt":"","createDate":"2026-06-17 18:30:00","deliveredDate":"2026-06-17 18:30:02","payload":{"event":"domain.expiring","id":"evt-9","createdAt":"2026-06-17T18:30:00Z","data":{"domain":"example.com","daysToExpire":30}}}}`)
	})

	d, err := c.Webhook.Delivery(context.Background(), 9001)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("body should carry only credentials: %v", got)
	}
	if d.ID != 9001 || d.EndpointID != 42 || d.EventType != "domain.expiring" || d.EventID != "evt-9" || d.Status != "DELIVERED" || d.HTTPStatus != 200 {
		t.Errorf("delivery = %+v", d)
	}
	if d.Payload == nil || d.Payload["event"] != "domain.expiring" || d.Payload["id"] != "evt-9" {
		t.Errorf("payload = %+v", d.Payload)
	}
	data, ok := d.Payload["data"].(map[string]any)
	if !ok || data["domain"] != "example.com" || data["daysToExpire"] != float64(30) {
		t.Errorf("payload data = %+v", d.Payload["data"])
	}
}

func TestWebhookEventTypes(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/webhook/eventTypes" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = webhookTestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","eventTypes":["domain.registered","domain.renewed","dns.record.created","webhook.test"]}`)
	})

	types, err := c.Webhook.EventTypes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("body should carry only credentials: %v", got)
	}
	if len(types) != 4 || types[0] != "domain.registered" || types[3] != "webhook.test" {
		t.Errorf("types = %v", types)
	}
}
