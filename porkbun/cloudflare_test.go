package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func assertCloudflarePost(t *testing.T, r *http.Request, path string) {
	t.Helper()
	if r.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", r.Method)
	}
	if r.URL.Path != path {
		t.Errorf("path = %s, want %s", r.URL.Path, path)
	}
}

func assertCloudflareGet(t *testing.T, r *http.Request, path string) {
	t.Helper()
	if r.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", r.Method)
	}
	if r.URL.Path != path {
		t.Errorf("path = %s, want %s", r.URL.Path, path)
	}
}

func decodeCloudflareBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	data, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("body not JSON object: %v (%s)", err, data)
	}
	return body
}

func TestCloudflareReadEndpoints(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cloudflare/getConnection":
			assertCloudflareGet(t, r, "/cloudflare/getConnection")
			io.WriteString(w, `{"status":"SUCCESS","connected":true,"cfAccountId":"abc123","cfAccountName":"Acme","connectUrl":"https://porkbun.com/connect","nextStep":"authorize"}`)
		case "/cloudflare/inventory":
			assertCloudflareGet(t, r, "/cloudflare/inventory")
			io.WriteString(w, `{"status":"SUCCESS","domains":[{"domain":"example.com","state":"eligible","reason":"ready","zoneId":"z1"}],"counts":{"eligible":1}}`)
		case "/cloudflare/preview/example.com":
			assertCloudflareGet(t, r, "/cloudflare/preview/example.com")
			io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","records":[{"type":"A","name":"example.com","content":"1.2.3.4","ttl":600}],"skipped":[{"type":"SOA","name":"example.com","reason":"system"}]}`)
		case "/cloudflare/getQueue":
			assertCloudflareGet(t, r, "/cloudflare/getQueue")
			io.WriteString(w, `{"status":"SUCCESS","queue":[{"domain":"example.com","status":"connected","message":"done","zoneId":"z1","cfAccountId":"abc123","previousNameservers":["p1"],"assignedNameservers":["a1"],"queuedAt":"t0","updatedAt":"t1","completedAt":"t2"}],"counts":{"connected":1}}`)
		case "/cloudflare/get/example.com":
			assertCloudflareGet(t, r, "/cloudflare/get/example.com")
			io.WriteString(w, `{"status":"SUCCESS","queue":{"domain":"example.com","status":"activating","message":"waiting","zoneId":"z1"}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	conn, err := c.Cloudflare.GetConnection(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !conn.Connected || conn.CFAccountID != "abc123" || conn.CFAccountName != "Acme" || conn.ConnectURL == "" || conn.NextStep != "authorize" {
		t.Errorf("connection = %+v", conn)
	}

	inv, err := c.Cloudflare.Inventory(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Domains) != 1 || inv.Domains[0].Domain != "example.com" || inv.Domains[0].State != "eligible" || inv.Domains[0].Reason != "ready" || inv.Domains[0].ZoneID != "z1" || inv.Counts["eligible"] != 1 {
		t.Errorf("inventory = %+v", inv)
	}

	preview, err := c.Cloudflare.Preview(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if preview.Domain != "example.com" || len(preview.Records) != 1 || preview.Records[0].Type != "A" || preview.Records[0].Content != "1.2.3.4" || preview.Records[0].TTL != 600 {
		t.Errorf("preview records = %+v", preview.Records)
	}
	if len(preview.Skipped) != 1 || preview.Skipped[0].Name != "example.com" || preview.Skipped[0].Reason != "system" {
		t.Errorf("preview skipped = %+v", preview.Skipped)
	}

	queue, err := c.Cloudflare.GetQueue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(queue.Queue) != 1 || queue.Queue[0].Domain != "example.com" || queue.Queue[0].Status != "connected" || queue.Queue[0].Message != "done" || queue.Queue[0].ZoneID != "z1" || queue.Queue[0].CFAccountID != "abc123" || len(queue.Queue[0].PreviousNameservers) != 1 || len(queue.Queue[0].AssignedNameservers) != 1 || queue.Queue[0].CompletedAt != "t2" || queue.Counts["connected"] != 1 {
		t.Errorf("queue = %+v", queue)
	}

	move, err := c.Cloudflare.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if move.Domain != "example.com" || move.Status != "activating" || move.Message != "waiting" || move.ZoneID != "z1" {
		t.Errorf("move = %+v", move)
	}
}

func TestCloudflareZoneAndSettings(t *testing.T) {
	var setBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cloudflare/getZone/example.com":
			assertCloudflareGet(t, r, "/cloudflare/getZone/example.com")
			io.WriteString(w, `{"status":"SUCCESS","zone":{"id":"z1","name":"example.com","status":"active","paused":false,"nameservers":["ns1.example.com","ns2.example.com"],"activatedOn":"today"},"publicNameservers":["pub1.example.com"],"nameserversDrifted":true}`)
		case "/cloudflare/getZoneSettings/example.com":
			assertCloudflareGet(t, r, "/cloudflare/getZoneSettings/example.com")
			io.WriteString(w, `{"status":"SUCCESS","ssl":"flexible","always_use_https":"on","automatic_https_rewrites":"on","min_tls_version":"1.2","development_mode":"off","cache_level":"aggressive","warnings":["ssl is flexible"]}`)
		case "/cloudflare/setZoneSettings/example.com":
			assertCloudflarePost(t, r, "/cloudflare/setZoneSettings/example.com")
			setBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","applied":{"ssl":"full"},"failed":{"min_tls_version":"not supported"},"warnings":["partial"]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	zone, err := c.Cloudflare.GetZone(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if zone.Zone.ID != "z1" || zone.Zone.Name != "example.com" || zone.Zone.Status != "active" || zone.Zone.Paused.Bool() || len(zone.Zone.Nameservers) != 2 || zone.Zone.ActivatedOn != "today" || len(zone.PublicNameservers) != 1 || !zone.NameserversDrifted.Bool() {
		t.Errorf("zone = %+v", zone)
	}

	settings, err := c.Cloudflare.GetZoneSettings(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if settings.SSL != "flexible" || settings.AlwaysUseHTTPS != "on" || settings.AutomaticHTTPSRewrites != "on" || settings.MinTLSVersion != "1.2" || settings.DevelopmentMode != "off" || settings.CacheLevel != "aggressive" || len(settings.Warnings) != 1 || settings.Warnings[0] != "ssl is flexible" {
		t.Errorf("settings = %+v", settings)
	}

	update, err := c.Cloudflare.SetZoneSettings(context.Background(), "example.com", CloudflareZoneSettingsInput{
		SSL:           "full",
		MinTLSVersion: "1.2",
		DryRun:        true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if setBody["ssl"] != "full" || setBody["min_tls_version"] != "1.2" || setBody["dryRun"] != true {
		t.Errorf("setZoneSettings body = %v", setBody)
	}
	if _, ok := setBody["cache_level"]; ok {
		t.Errorf("unset field cache_level unexpectedly sent: %v", setBody)
	}
	if update.Applied["ssl"] != "full" || update.Failed["min_tls_version"] != "not supported" || len(update.Warnings) != 1 {
		t.Errorf("setZoneSettings result = %+v", update)
	}
}

func TestCloudflareConnectDisconnectRetryRollback(t *testing.T) {
	var connectBody, disconnectBody, retryBody, rollbackBody map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cloudflare/connect":
			assertCloudflarePost(t, r, "/cloudflare/connect")
			connectBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","queued":{"example.com":"queued"},"skipped":{"example.net":"DNSSEC live"},"alreadyQueued":{"example.org":"in queue"},"summary":{"total":3,"queued":1,"skipped":1,"alreadyQueued":1},"warnings":["warn"]}`)
		case "/cloudflare/disconnect":
			assertCloudflarePost(t, r, "/cloudflare/disconnect")
			disconnectBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","disconnected":true,"message":"bye","warnings":["dw"]}`)
		case "/cloudflare/retry/example.com":
			assertCloudflarePost(t, r, "/cloudflare/retry/example.com")
			retryBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","queue":{"domain":"example.com","status":"queued","message":"again"},"warnings":["rw"]}`)
		case "/cloudflare/rollback/example.com":
			assertCloudflarePost(t, r, "/cloudflare/rollback/example.com")
			rollbackBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","queue":{"domain":"example.com","status":"undone","message":"restored","previousNameservers":["cf1"],"assignedNameservers":["pb1"]}}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	connect, err := c.Cloudflare.Connect(context.Background(), CloudflareConnectInput{
		Domains: []string{"example.com", "example.net"},
		DryRun:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	domains, ok := connectBody["domains"].([]any)
	if !ok || len(domains) != 2 || domains[0] != "example.com" || domains[1] != "example.net" || connectBody["dryRun"] != true {
		t.Errorf("connect body = %v", connectBody)
	}
	if connect.Queued["example.com"] != "queued" || connect.Skipped["example.net"] != "DNSSEC live" || connect.AlreadyQueued["example.org"] != "in queue" || connect.Summary.Total != 3 || connect.Summary.Queued != 1 || connect.Summary.Skipped != 1 || connect.Summary.AlreadyQueued != 1 || len(connect.Warnings) != 1 {
		t.Errorf("connect = %+v", connect)
	}

	disconnect, err := c.Cloudflare.Disconnect(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if disconnectBody["dryRun"] != true || !disconnect.Disconnected || disconnect.Message != "bye" || len(disconnect.Warnings) != 1 {
		t.Errorf("disconnect body=%v result=%+v", disconnectBody, disconnect)
	}

	retry, retryWarnings, err := c.Cloudflare.Retry(context.Background(), "example.com", true)
	if err != nil {
		t.Fatal(err)
	}
	if retryBody["dryRun"] != true || retry.Domain != "example.com" || retry.Status != "queued" || retry.Message != "again" || len(retryWarnings) != 1 {
		t.Errorf("retry body=%v move=%+v warnings=%v", retryBody, retry, retryWarnings)
	}

	rollback, rollbackWarnings, err := c.Cloudflare.Rollback(context.Background(), "example.com", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := rollbackBody["dryRun"]; ok {
		t.Errorf("rollback dryRun false should not be sent: %v", rollbackBody)
	}
	if rollback.Domain != "example.com" || rollback.Status != "undone" || rollback.Message != "restored" || len(rollback.PreviousNameservers) != 1 || len(rollback.AssignedNameservers) != 1 || len(rollbackWarnings) != 0 {
		t.Errorf("rollback move=%+v warnings=%v", rollback, rollbackWarnings)
	}
}

func TestCloudflareSetProxyAndRecords(t *testing.T) {
	var (
		proxyBody, createBody, editBody, deleteBody map[string]any
	)
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cloudflare/setProxy/example.com":
			assertCloudflarePost(t, r, "/cloudflare/setProxy/example.com")
			proxyBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","applied":[{"id":"r1","name":"example.com","type":"A"}],"skipped":[{"id":"r2","name":"www.example.com","type":"TXT","reason":"not proxiable"}],"warnings":["mx risk"]}`)
		case "/cloudflare/getRecords/example.com":
			assertCloudflareGet(t, r, "/cloudflare/getRecords/example.com")
			io.WriteString(w, `{"status":"SUCCESS","records":[{"id":"r1","name":"example.com","type":"A","content":"192.0.2.1","ttl":"600","priority":0,"proxied":true,"proxiable":true,"comment":"note"},{"id":"r2","name":"www.example.com","type":"TXT","content":"v=spf1","ttl":300,"priority":0,"proxied":false,"proxiable":false}]}`)
		case "/cloudflare/createRecord/example.com":
			assertCloudflarePost(t, r, "/cloudflare/createRecord/example.com")
			createBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","id":"r1","name":"www.example.com","type":"A","content":"192.0.2.1","ttl":"300","priority":10,"proxied":true,"proxiable":true,"comment":"note","warnings":["cw"]}`)
		case "/cloudflare/editRecord/example.com/r1":
			assertCloudflarePost(t, r, "/cloudflare/editRecord/example.com/r1")
			editBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","record":{"id":"r1","name":"www.example.com","type":"A","content":"192.0.2.2","ttl":600,"priority":0,"proxied":false,"proxiable":true},"previous":{"id":"r1","name":"www.example.com","type":"A","content":"192.0.2.1","ttl":300,"priority":0,"proxied":true,"proxiable":true},"warnings":["ew"]}`)
		case "/cloudflare/deleteRecord/example.com/r1":
			assertCloudflarePost(t, r, "/cloudflare/deleteRecord/example.com/r1")
			deleteBody = decodeCloudflareBody(t, r)
			io.WriteString(w, `{"status":"SUCCESS","record":{"id":"r1","name":"www.example.com","type":"A","content":"192.0.2.1","ttl":300,"priority":0,"proxied":true,"proxiable":true},"warnings":["dlw"]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})

	proxy, err := c.Cloudflare.SetProxy(context.Background(), "example.com", CloudflareProxyInput{
		Enabled: true,
		Records: []string{"@", "www"},
		DryRun:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	records, ok := proxyBody["records"].([]any)
	if proxyBody["enabled"] != true || !ok || len(records) != 2 || records[0] != "@" || proxyBody["dryRun"] != true {
		t.Errorf("setProxy body = %v", proxyBody)
	}
	if len(proxy.Applied) != 1 || proxy.Applied[0].ID != "r1" || proxy.Applied[0].Name != "example.com" || proxy.Applied[0].Type != "A" || len(proxy.Skipped) != 1 || proxy.Skipped[0].Reason != "not proxiable" || len(proxy.Warnings) != 1 {
		t.Errorf("setProxy = %+v", proxy)
	}

	gotRecords, err := c.Cloudflare.GetRecords(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(gotRecords) != 2 || gotRecords[0].ID != "r1" || gotRecords[0].TTL != 600 || !gotRecords[0].Proxied.Bool() || !gotRecords[0].Proxiable.Bool() || gotRecords[0].Comment != "note" || gotRecords[1].TTL != 300 || gotRecords[1].Proxied.Bool() || gotRecords[1].Proxiable.Bool() {
		t.Errorf("getRecords = %+v", gotRecords)
	}

	ttl, priority := 300, 10
	proxied := true
	comment := "note"
	created, err := c.Cloudflare.CreateRecord(context.Background(), "example.com", CloudflareRecordInput{
		Type:     "A",
		Name:     "www",
		Content:  "192.0.2.1",
		TTL:      &ttl,
		Priority: &priority,
		Proxied:  &proxied,
		Comment:  &comment,
		DryRun:   true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if createBody["type"] != "A" || createBody["name"] != "www" || createBody["content"] != "192.0.2.1" || createBody["ttl"] != float64(300) || createBody["priority"] != float64(10) || createBody["proxied"] != true || createBody["comment"] != "note" || createBody["dryRun"] != true {
		t.Errorf("createRecord body = %v", createBody)
	}
	if created.ID != "r1" || created.Type != "A" || created.Content != "192.0.2.1" || created.TTL != 300 || created.Priority != 10 || !created.Proxied.Bool() || !created.Proxiable.Bool() || created.Comment != "note" || len(created.Warnings) != 1 {
		t.Errorf("createRecord = %+v", created)
	}

	ttl2 := 600
	proxied2 := false
	data := map[string]any{"flags": "1"}
	edited, err := c.Cloudflare.EditRecord(context.Background(), "example.com", "r1", CloudflareRecordInput{
		Content: "192.0.2.2",
		TTL:     &ttl2,
		Proxied: &proxied2,
		Data:    data,
		DryRun:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if editBody["content"] != "192.0.2.2" || editBody["ttl"] != float64(600) || editBody["proxied"] != false || editBody["dryRun"] != true {
		t.Errorf("editRecord body = %v", editBody)
	}
	if _, ok := editBody["type"]; ok {
		t.Errorf("unset edit field type sent: %v", editBody)
	}
	if _, ok := editBody["name"]; ok {
		t.Errorf("unset edit field name sent: %v", editBody)
	}
	dataMap, ok := editBody["data"].(map[string]any)
	if !ok || dataMap["flags"] != "1" {
		t.Errorf("editRecord data = %v", editBody["data"])
	}
	if edited.ID != "r1" || edited.Content != "192.0.2.2" || edited.TTL != 600 || edited.Proxied.Bool() || edited.Previous == nil || edited.Previous.Content != "192.0.2.1" || !edited.Previous.Proxied.Bool() || len(edited.Warnings) != 1 {
		t.Errorf("editRecord = %+v previous=%+v", edited, edited.Previous)
	}

	deleted, err := c.Cloudflare.DeleteRecord(context.Background(), "example.com", "r1", true)
	if err != nil {
		t.Fatal(err)
	}
	if deleteBody["dryRun"] != true {
		t.Errorf("deleteRecord body = %v", deleteBody)
	}
	if deleted.ID != "r1" || deleted.Content != "192.0.2.1" || !deleted.Proxied.Bool() || len(deleted.Warnings) != 1 {
		t.Errorf("deleteRecord = %+v", deleted)
	}
}
