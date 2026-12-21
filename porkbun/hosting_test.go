package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"testing"
)

func hostingReq(t *testing.T, r *http.Request, wantPath, wantJSON string) map[string]any {
	t.Helper()
	if r.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", r.Method)
	}
	if r.URL.Path != wantPath {
		t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
	}
	var got map[string]any
	if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	if got["apikey"] != "pk1_test" || got["secretapikey"] != "sk1_secret" {
		t.Errorf("credentials not injected: %v", got)
	}
	if wantJSON != "" {
		var want map[string]any
		if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
			t.Fatalf("bad want JSON: %v", err)
		}
		for k, v := range want {
			if !reflect.DeepEqual(got[k], v) {
				t.Errorf("body[%q] = %#v, want %#v", k, got[k], v)
			}
		}
	}
	return got
}

func hostingGetReq(t *testing.T, r *http.Request, wantPath string, wantQuery map[string]string) {
	t.Helper()
	if r.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", r.Method)
	}
	if r.URL.Path != wantPath {
		t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
	}
	if r.Header.Get("X-API-Key") != "pk1_test" || r.Header.Get("X-Secret-API-Key") != "sk1_secret" {
		t.Errorf("credentials not injected: %v", r.Header)
	}
	q := r.URL.Query()
	if len(q) != len(wantQuery) {
		t.Errorf("query = %v, want %v", q, wantQuery)
	}
	for k, v := range wantQuery {
		if got := q.Get(k); got != v {
			t.Errorf("query[%q] = %q, want %q", k, got, v)
		}
	}
}

func hostingNoKey(t *testing.T, got map[string]any, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if _, ok := got[k]; ok {
			t.Errorf("body unexpectedly contains %q: %v", k, got)
		}
	}
}

func hostingTestPtr(s string) *string { return &s }

func TestHostingPlans(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingGetReq(t, r, "/hosting/plans", nil)
		io.WriteString(w, `{"status":"SUCCESS","plans":[{"product":"secureStaticHosting","plan":"monthly","sku":"PIXIESECURESTATICM2","interval":"month","price":300,"priceFormatted":"$3.00/month","trialDays":15,"name":"Static","features":{"bandwidth":0},"productName":"Secure Static Hosting","displayName":"Secure Static Hosting - Monthly","bestFor":"sites built as files","featuresText":["unmetered bandwidth"]}]}`)
	})
	plans, err := c.Hosting.Plans(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 {
		t.Fatalf("len = %d, want 1", len(plans))
	}
	p := plans[0]
	if p.SKU != "PIXIESECURESTATICM2" || p.Price != 300 || p.TrialDays != 15 || p.ProductName != "Secure Static Hosting" {
		t.Errorf("plan = %+v", p)
	}
	if p.Features["bandwidth"] != float64(0) {
		t.Errorf("features = %v", p.Features)
	}
	if len(p.FeaturesText) != 1 || p.FeaturesText[0] != "unmetered bandwidth" {
		t.Errorf("featuresText = %v", p.FeaturesText)
	}
}

func TestHostingGet(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingGetReq(t, r, "/hosting/get/example.com", nil)
		io.WriteString(w, `{"status":"SUCCESS","hosting":{"domain":"example.com","product":"cloudWordPress","status":"ACTIVE","plan":"monthly","server":"s1","isTrial":true,"autoRenew":true,"expireDate":"2027-01-01","pendingRetire":false,"cost":{"amount":1200,"formatted":"$12.00","interval":"month"},"wordpress":{"restUrl":"https://example.com/wp-json/","adminUrl":"https://example.com/wp-admin/","site":{"siteId":42,"phpVersion":"8.4","availablePhpVersions":["8.3","8.4"],"wordPressVersion":"latest","ssl":{"issued":true,"expiresAt":"2027-02-01"},"storage":{"usedBytes":1024,"quotaBytes":10240,"percentUsed":10.5,"note":"fresh"},"searchVisibility":{"visible":false,"checkedAt":"2026-01-01"},"staging":{"url":"https://example.stagebun.com","status":"ACTIVE","operation":"CREATE","operationState":"done"},"operations":[{"id":7,"type":"restore","target":"live","state":"done","createdAt":"2026-01-01","updatedAt":"2026-01-02","error":"boom"}]}}}}`)
	})
	h, err := c.Hosting.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if h == nil || h.Domain != "example.com" || h.Product != "cloudWordPress" || !h.IsTrial || h.ExpireDate != "2027-01-01" {
		t.Fatalf("hosting = %+v", h)
	}
	if h.Cost["amount"] != float64(1200) {
		t.Errorf("cost = %v", h.Cost)
	}
	if h.WordPress == nil || h.WordPress.Site == nil {
		t.Fatalf("wordpress = %+v", h.WordPress)
	}
	s := h.WordPress.Site
	if s.SiteID != 42 || s.PHPVersion != "8.4" || len(s.AvailablePHPVersions) != 2 || s.WordPressVersion != "latest" {
		t.Errorf("site = %+v", s)
	}
	if s.SSL == nil || !s.SSL.Issued || s.SSL.ExpiresAt != "2027-02-01" {
		t.Errorf("ssl = %+v", s.SSL)
	}
	if s.Storage == nil || s.Storage.UsedBytes != 1024 || s.Storage.PercentUsed != 10.5 {
		t.Errorf("storage = %+v", s.Storage)
	}
	if s.SearchVisibility == nil || s.SearchVisibility.Visible || s.SearchVisibility.CheckedAt != "2026-01-01" {
		t.Errorf("searchVisibility = %+v", s.SearchVisibility)
	}
	if s.Staging == nil || s.Staging.URL != "https://example.stagebun.com" || s.Staging.OperationState != "done" {
		t.Errorf("staging = %+v", s.Staging)
	}
	if len(s.Operations) != 1 || s.Operations[0].ID != 7 || s.Operations[0].Error != "boom" {
		t.Errorf("operations = %+v", s.Operations)
	}
}

func TestHostingGetNone(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingGetReq(t, r, "/hosting/get/none.example", nil)
		io.WriteString(w, `{"status":"SUCCESS","hosting":null}`)
	})
	h, err := c.Hosting.Get(context.Background(), "none.example")
	if err != nil {
		t.Fatal(err)
	}
	if h != nil {
		t.Errorf("hosting = %+v, want nil", h)
	}
}

func TestHostingListBackups(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/backups/example.com", `{"staging":true,"limit":5,"type":"files"}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","target":"staging","backups":[{"id":"b1","type":"files","onDemand":true,"createdAt":"2026-01-01T00:00:00Z","bytes":2048},{"id":"b2","type":"database","onDemand":false,"createdAt":"2026-01-02T00:00:00Z","bytes":null}],"count":2,"total":3,"retention":"30d","message":"ok"}`)
	})
	res, err := c.Hosting.ListBackups(context.Background(), "example.com", HostingBackupListInput{Staging: true, Limit: 5, Type: "files"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Target != "staging" || res.Count != 2 || res.Total != 3 || res.Retention != "30d" || res.Message != "ok" {
		t.Errorf("res = %+v", res)
	}
	if len(res.Backups) != 2 {
		t.Fatalf("backups = %+v", res.Backups)
	}
	if res.Backups[0].ID != "b1" || !res.Backups[0].OnDemand || res.Backups[0].Bytes == nil || *res.Backups[0].Bytes != 2048 {
		t.Errorf("backup[0] = %+v", res.Backups[0])
	}
	if res.Backups[1].Bytes != nil {
		t.Errorf("backup[1].Bytes = %v, want nil", *res.Backups[1].Bytes)
	}
}

func TestHostingCreate(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/create/example.com", `{"sku":"PIXIESECURESTATICM2","acknowledgedCost":300,"agreeToTerms":"yes","agreeToNameserverChange":true,"confirmDnsChanges":true,"payWith":"usdc","usdcCheckoutId":"co1","cardPaymentId":"cp1","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","orderId":99,"hosting":{"domain":"example.com","product":"secureStaticHosting","plan":"monthly","server":"s1","status":"PENDING","trial":true,"trialEndsAt":null,"autoRenew":true,"sku":"PIXIESECURESTATICM2"},"charged":0,"cost":{"amount":300,"formatted":"$3.00","interval":"month"},"message":"provisioning"}`)
	})
	res, err := c.Hosting.Create(context.Background(), "example.com", HostingCreateInput{
		SKU:                     "PIXIESECURESTATICM2",
		AcknowledgedCost:        300,
		AgreeToTerms:            "yes",
		AgreeToNameserverChange: true,
		ConfirmDNSChanges:       true,
		PayWith:                 "usdc",
		USDCCheckoutID:          "co1",
		CardPaymentID:           "cp1",
		DryRun:                  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.OrderID != 99 || res.Charged != 0 || res.Message != "provisioning" {
		t.Errorf("res = %+v", res)
	}
	if res.Hosting == nil || res.Hosting.Status != "PENDING" || !res.Hosting.Trial || res.Hosting.TrialEndsAt != nil || res.Hosting.SKU != "PIXIESECURESTATICM2" {
		t.Errorf("hosting = %+v", res.Hosting)
	}
	if res.Cost == nil || res.Cost.Amount != 300 || res.Cost.Interval != "month" {
		t.Errorf("cost = %+v", res.Cost)
	}
}

func TestHostingDelete(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/delete/example.com", `{"confirm":"example.com","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","warnings":["dns write warning"],"message":"deprovision scheduled"}`)
	})
	warnings, err := c.Hosting.Delete(context.Background(), "example.com", HostingDeleteInput{Confirm: "example.com", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0] != "dns write warning" {
		t.Errorf("warnings = %v", warnings)
	}
}

func TestHostingUpdateAutoRenew(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/updateAutoRenew/example.com", `{"autoRenew":true,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","product":"cloudWordPress","autoRenew":true,"isTrial":false,"expireDate":"2027-01-01","cost":{"amount":1200,"formatted":"$12.00","interval":"month"},"message":"auto-renew on"}`)
	})
	res, err := c.Hosting.UpdateAutoRenew(context.Background(), "example.com", true, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || !res.AutoRenew || res.ExpireDate != "2027-01-01" || res.Message != "auto-renew on" {
		t.Errorf("res = %+v", res)
	}
	if res.Cost == nil || res.Cost.Amount != 1200 || res.Cost.Formatted != "$12.00" {
		t.Errorf("cost = %+v", res.Cost)
	}
}

func TestHostingCreateBackup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/createBackup/example.com", `{"staging":true,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"backup started"}`)
	})
	res, err := c.Hosting.CreateBackup(context.Background(), "example.com", HostingCreateBackupInput{Staging: true, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "backup started" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingDeleteBackup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/deleteBackup/example.com", `{"id":"b1","staging":true,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"backup deleted"}`)
	})
	res, err := c.Hosting.DeleteBackup(context.Background(), "example.com", HostingDeleteBackupInput{ID: "b1", Staging: true, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "backup deleted" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingRestoreBackup(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/restoreBackup/example.com", `{"fsId":"fs1","dbId":"db1","staging":true,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","target":"live","operation":{"id":12,"type":"restore","state":"queued"},"message":"restore queued"}`)
	})
	res, err := c.Hosting.RestoreBackup(context.Background(), "example.com", HostingRestoreBackupInput{FSID: "fs1", DBID: "db1", Staging: true, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Target != "live" || res.Message != "restore queued" {
		t.Errorf("res = %+v", res)
	}
	if res.Operation == nil || res.Operation.ID != 12 || res.Operation.Type != "restore" || res.Operation.State != "queued" {
		t.Errorf("operation = %+v", res.Operation)
	}
}

func TestHostingCreateStaging(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/createStaging/example.com", `{"fsId":"fs1","dbId":"db1","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","staging":{"url":"https://example.stagebun.com","status":"PROVISIONING","operation":"CREATE","operationState":"queued","builtFromBackup":{"files":"fs1","database":"db1"},"passwordProtection":{"enabled":true,"password":"pw"},"outbound":{"guardInstalled":true,"blockEmail":true,"blockApiRequests":false},"environment":"staging","ssl":{"issued":false},"createdAt":"2026-01-01T00:00:00Z"},"message":"queued"}`)
	})
	res, err := c.Hosting.CreateStaging(context.Background(), "example.com", HostingStagingBuildInput{FSID: "fs1", DBID: "db1", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "queued" || res.Staging == nil {
		t.Fatalf("res = %+v", res)
	}
	s := res.Staging
	if s.URL != "https://example.stagebun.com" || s.Status != "PROVISIONING" || s.Operation != "CREATE" || s.Environment != "staging" {
		t.Errorf("staging = %+v", s)
	}
	if s.BuiltFromBackup == nil || s.BuiltFromBackup.Files != "fs1" || s.BuiltFromBackup.Database != "db1" {
		t.Errorf("builtFromBackup = %+v", s.BuiltFromBackup)
	}
	if s.PasswordProtection == nil || !s.PasswordProtection.Enabled || s.PasswordProtection.Password != "pw" {
		t.Errorf("passwordProtection = %+v", s.PasswordProtection)
	}
	if s.Outbound == nil || !s.Outbound.GuardInstalled || !s.Outbound.BlockEmail || s.Outbound.BlockAPIRequests {
		t.Errorf("outbound = %+v", s.Outbound)
	}
	if s.SSL == nil || s.SSL.Issued || s.CreatedAt != "2026-01-01T00:00:00Z" {
		t.Errorf("staging = %+v", s)
	}
}

func TestHostingGetStaging(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		got := hostingReq(t, r, "/hosting/getStaging/example.com", "")
		if len(got) != 2 {
			t.Errorf("body = %v, want only credentials", got)
		}
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","staging":{"url":"https://example.stagebun.com","status":"ACTIVE","operation":"CREATE","operationState":"done","passwordProtection":{"enabled":true,"password":"pw"},"environment":"staging","ssl":{"issued":true}}}`)
	})
	res, err := c.Hosting.GetStaging(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Staging == nil || res.Staging.Status != "ACTIVE" || res.Staging.OperationState != "done" {
		t.Errorf("res = %+v", res)
	}
	if res.Staging.SSL == nil || !res.Staging.SSL.Issued {
		t.Errorf("ssl = %+v", res.Staging.SSL)
	}
}

func TestHostingDeleteStaging(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/deleteStaging/example.com", `{"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","operation":{"type":"DELETE","state":"queued"},"message":"deleting"}`)
	})
	res, err := c.Hosting.DeleteStaging(context.Background(), "example.com", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "deleting" || res.Operation == nil || res.Operation.Type != "DELETE" || res.Operation.State != "queued" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingResetStaging(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/resetStaging/example.com", `{"fsId":"fs2","dbId":"db2","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","operation":{"type":"RESET","state":"queued"},"message":"rebuilding"}`)
	})
	res, err := c.Hosting.ResetStaging(context.Background(), "example.com", HostingStagingBuildInput{FSID: "fs2", DBID: "db2", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Operation == nil || res.Operation.Type != "RESET" || res.Message != "rebuilding" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingPublishStaging(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/publishStaging/example.com", `{"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","operation":{"type":"PUBLISH","state":"queued"},"message":"publishing"}`)
	})
	res, err := c.Hosting.PublishStaging(context.Background(), "example.com", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Operation == nil || res.Operation.Type != "PUBLISH" || res.Operation.State != "queued" || res.Message != "publishing" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingSetStagingEnvironment(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/setStagingEnvironment/example.com", `{"type":"production","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","operation":{"type":"SET_ENVIRONMENT","state":"queued"},"message":"set"}`)
	})
	res, err := c.Hosting.SetStagingEnvironment(context.Background(), "example.com", "production", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Operation == nil || res.Operation.Type != "SET_ENVIRONMENT" || res.Message != "set" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingSetStagingGate(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/setStagingGate/example.com", `{"enabled":true,"password":"newpw","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","passwordProtection":{"enabled":true,"password":"newpw"},"message":"updated"}`)
	})
	enabled := true
	res, err := c.Hosting.SetStagingGate(context.Background(), "example.com", HostingStagingGateInput{Enabled: &enabled, Password: "newpw", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "updated" || res.PasswordProtection == nil || !res.PasswordProtection.Enabled || res.PasswordProtection.Password != "newpw" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingSetStagingGuard(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/setStagingGuard/example.com", `{"blockEmail":true,"blockApiRequests":false,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","operation":{"type":"SET_GUARD","state":"queued"},"message":"guard set"}`)
	})
	blockEmail := true
	blockAPI := false
	res, err := c.Hosting.SetStagingGuard(context.Background(), "example.com", HostingStagingGuardInput{BlockEmail: &blockEmail, BlockAPIRequests: &blockAPI, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Operation == nil || res.Operation.Type != "SET_GUARD" || res.Message != "guard set" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingSetPHPVersion(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/setPhpVersion/example.com", `{"version":"8.4","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"php set"}`)
	})
	res, err := c.Hosting.SetPHPVersion(context.Background(), "example.com", "8.4", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "php set" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingSetWordPressVersion(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/setWordPressVersion/example.com", `{"version":"previous","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"wp set"}`)
	})
	res, err := c.Hosting.SetWordPressVersion(context.Background(), "example.com", "previous", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "wp set" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingSetSearchVisibility(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/setSearchVisibility/example.com", `{"visible":false,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"hidden"}`)
	})
	res, err := c.Hosting.SetSearchVisibility(context.Background(), "example.com", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "hidden" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingReissueSSL(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/reissueSsl/example.com", `{"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","message":"ssl restarted"}`)
	})
	res, err := c.Hosting.ReissueSSL(context.Background(), "example.com", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.Message != "ssl restarted" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingListFiles(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingGetReq(t, r, "/hosting/files/example.com", map[string]string{"path": "assets"})
		io.WriteString(w, `{"status":"SUCCESS","path":"assets","files":["logo.png","css/"]}`)
	})
	res, err := c.Hosting.ListFiles(context.Background(), "example.com", "assets")
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != "assets" || len(res.Files) != 2 || res.Files[0] != "logo.png" || res.Files[1] != "css/" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingDeploy(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/deploy/example.com", `{"files":[{"path":"index.html","text":"<h1>Hi</h1>"},{"path":"logo.png","content":"iVBORw0KGgo="}]}`)
		io.WriteString(w, `{"status":"SUCCESS","deployed":["index.html","logo.png"],"skipped":[{"path":"evil.php","reason":"file type not allowed"}]}`)
	})
	res, err := c.Hosting.Deploy(context.Background(), "example.com", []HostingDeployFile{
		{Path: "index.html", Text: hostingTestPtr("<h1>Hi</h1>")},
		{Path: "logo.png", Content: hostingTestPtr("iVBORw0KGgo=")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Deployed) != 2 || res.Deployed[0] != "index.html" || res.Deployed[1] != "logo.png" {
		t.Errorf("deployed = %v", res.Deployed)
	}
	if len(res.Skipped) != 1 || res.Skipped[0].Path != "evil.php" || res.Skipped[0].Reason != "file type not allowed" {
		t.Errorf("skipped = %+v", res.Skipped)
	}
}

func TestHostingGetFile(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch calls {
		case 1:
			hostingReq(t, r, "/hosting/getFile/example.com", `{"path":"index.html"}`)
			io.WriteString(w, `{"status":"SUCCESS","files":[{"path":"index.html","size":13,"text":"<h1>Hi</h1>"}]}`)
		default:
			hostingReq(t, r, "/hosting/getFile/example.com", `{"paths":["a.txt","b.bin","c.txt"]}`)
			io.WriteString(w, `{"status":"SUCCESS","files":[{"path":"a.txt","size":2,"text":"hi"},{"path":"b.bin","size":3,"content":"AQID"},{"path":"c.txt","error":"not found"}]}`)
		}
	})
	one, err := c.Hosting.GetFile(context.Background(), "example.com", HostingGetFileInput{Path: "index.html"})
	if err != nil {
		t.Fatal(err)
	}
	if len(one) != 1 || one[0].Path != "index.html" || one[0].Text != "<h1>Hi</h1>" || one[0].Size != 13 {
		t.Errorf("one = %+v", one)
	}
	many, err := c.Hosting.GetFile(context.Background(), "example.com", HostingGetFileInput{Paths: []string{"a.txt", "b.bin", "c.txt"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(many) != 3 {
		t.Fatalf("many = %+v", many)
	}
	if many[0].Text != "hi" {
		t.Errorf("many[0] = %+v", many[0])
	}
	if many[1].Content != "AQID" || many[1].Size != 3 {
		t.Errorf("many[1] = %+v", many[1])
	}
	if many[2].Error != "not found" {
		t.Errorf("many[2] = %+v", many[2])
	}
}

func TestHostingMakeDir(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/makeDir/example.com", `{"path":"assets/img"}`)
		io.WriteString(w, `{"status":"SUCCESS","created":"assets/img"}`)
	})
	res, err := c.Hosting.MakeDir(context.Background(), "example.com", "assets/img")
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != "assets/img" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingDeleteFile(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/deleteFile/example.com", `{"path":"old","recursive":true}`)
		io.WriteString(w, `{"status":"SUCCESS","deleted":"old","alreadyAbsent":true}`)
	})
	res, err := c.Hosting.DeleteFile(context.Background(), "example.com", HostingDeleteFileInput{Path: "old", Recursive: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Deleted != "old" || !res.AlreadyAbsent {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingCreateWPCredentials(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/createWpCredentials/example.com", `{"role":"administrator","acknowledgeFullAccess":true,"name":"Acme-Agent","dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","credentials":{"uuid":"u-1","username":"porkbun-agent","applicationPassword":"abcd EFGH","role":"administrator","name":"Acme-Agent","restUrl":"https://example.com/wp-json/","authorization":"Basic abc"},"message":"created"}`)
	})
	res, err := c.Hosting.CreateWPCredentials(context.Background(), "example.com", HostingWPCredentialsCreateInput{
		Role:                  "administrator",
		AcknowledgeFullAccess: true,
		Name:                  "Acme-Agent",
		DryRun:                true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Message != "created" || res.Credentials == nil {
		t.Fatalf("res = %+v", res)
	}
	cr := res.Credentials
	if cr.UUID != "u-1" || cr.Username != "porkbun-agent" || cr.ApplicationPassword != "abcd EFGH" || cr.Role != "administrator" || cr.Name != "Acme-Agent" || cr.RestURL != "https://example.com/wp-json/" || cr.Authorization != "Basic abc" {
		t.Errorf("credentials = %+v", cr)
	}
}

func TestHostingGetWPCredentials(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingGetReq(t, r, "/hosting/getWpCredentials/example.com", map[string]string{"wpUser": "porkbun-agent"})
		io.WriteString(w, `{"status":"SUCCESS","wpUser":"porkbun-agent","wpUsers":["porkbun-agent","admin"],"credentials":[{"uuid":"u-1","wpUser":"porkbun-agent","name":"agent","created":"2026-01-01","lastUsed":"2026-01-02"}]}`)
	})
	res, err := c.Hosting.GetWPCredentials(context.Background(), "example.com", "porkbun-agent")
	if err != nil {
		t.Fatal(err)
	}
	if res.WPUser != "porkbun-agent" || len(res.WPUsers) != 2 || len(res.Credentials) != 1 {
		t.Fatalf("res = %+v", res)
	}
	cr := res.Credentials[0]
	if cr.UUID != "u-1" || cr.WPUser != "porkbun-agent" || cr.Name != "agent" || cr.Created != "2026-01-01" || cr.LastUsed != "2026-01-02" {
		t.Errorf("credential = %+v", cr)
	}
}

func TestHostingDeleteWPCredentials(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		got := hostingReq(t, r, "/hosting/deleteWpCredentials/example.com", `{"uuid":"u-1","dryRun":true}`)
		hostingNoKey(t, got, "all", "wpUser")
		io.WriteString(w, `{"status":"SUCCESS","revoked":"u-1","wpUsers":["porkbun-agent"],"message":"revoked"}`)
	})
	res, err := c.Hosting.DeleteWPCredentials(context.Background(), "example.com", HostingWPCredentialsRevokeInput{UUID: "u-1", DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Revoked != "u-1" || res.Message != "revoked" || len(res.WPUsers) != 1 || res.WPUsers[0] != "porkbun-agent" {
		t.Errorf("res = %+v", res)
	}
}

func TestHostingWPRequest(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/wpRequest/example.com", `{"method":"POST","path":"/wp/v2/pages/12","query":{"context":"edit"},"body":{"content":"hi"},"embed":true,"asAdministrator":true,"acknowledgeFullAccess":true,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","httpStatus":200,"actsAs":"porkbun-agent","data":{"id":12,"content":"hi"},"total":1,"totalPages":1,"message":"ok"}`)
	})
	res, err := c.Hosting.WPRequest(context.Background(), "example.com", HostingWPRequestInput{
		Method:                "POST",
		Path:                  "/wp/v2/pages/12",
		Query:                 map[string]any{"context": "edit"},
		Body:                  map[string]any{"content": "hi"},
		Embed:                 true,
		AsAdministrator:       true,
		AcknowledgeFullAccess: true,
		DryRun:                true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.HTTPStatus != 200 || res.ActsAs != "porkbun-agent" || res.Total != 1 || res.TotalPages != 1 || res.Message != "ok" {
		t.Errorf("res = %+v", res)
	}
	data, ok := res.Data.(map[string]any)
	if !ok || data["id"] != float64(12) || data["content"] != "hi" {
		t.Errorf("data = %#v", res.Data)
	}
}

func TestHostingWPUploadMedia(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/wpUploadMedia/example.com", `{"data":"aGVsbG8=","filename":"hello.txt","title":"Hello","altText":"alt","caption":"cap","postId":5,"asAdministrator":true,"acknowledgeFullAccess":true,"dryRun":true}`)
		io.WriteString(w, `{"status":"SUCCESS","media":{"id":77,"url":"https://example.com/wp-content/uploads/hello.txt","mimeType":"text/plain","title":"Hello","altText":"alt"},"actsAs":"admin","message":"uploaded"}`)
	})
	res, err := c.Hosting.WPUploadMedia(context.Background(), "example.com", HostingWPMediaInput{
		Data:                  "aGVsbG8=",
		Filename:              "hello.txt",
		Title:                 "Hello",
		AltText:               "alt",
		Caption:               "cap",
		PostID:                5,
		AsAdministrator:       true,
		AcknowledgeFullAccess: true,
		DryRun:                true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.ActsAs != "admin" || res.Message != "uploaded" || res.Media == nil {
		t.Fatalf("res = %+v", res)
	}
	m := res.Media
	if m.ID != 77 || m.URL != "https://example.com/wp-content/uploads/hello.txt" || m.MimeType != "text/plain" || m.Title != "Hello" || m.AltText != "alt" {
		t.Errorf("media = %+v", m)
	}
}

func TestHostingManifest(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/manifest/example.com", `{"artifacts":[{"path":"apm/products.json","name":"Products","type":"schema.org/Product","format":"json","schema":"https://schema.org/Product","source":"catalog","updated":"2026-01-01","id":"products","description":"catalog data","ttl":3600}],"entity":{"name":"Example"},"policy":{"ai":"allowed"},"endpoints":[{"url":"https://example.com"}],"notes":"hello","markArtifacts":true}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","ansName":"example.com","manifestId":"m1","manifest":{"version":1},"manifestPath":".well-known/apm.json","signingInput":"abc","signWith":{"alg":"ES256","keyType":"P-256","fingerprint":"fp","validTo":"2027-01-01"},"howToSign":"sign it","note":"hello","markedArtifacts":["apm/products.json"],"unmarkedArtifacts":[{"path":"apm/data.json","reason":"no comment syntax"}]}`)
	})
	res, err := c.Hosting.Manifest(context.Background(), "example.com", HostingManifestInput{
		Artifacts: []HostingManifestArtifact{{
			Path:        "apm/products.json",
			Name:        "Products",
			Type:        "schema.org/Product",
			Format:      "json",
			Schema:      "https://schema.org/Product",
			Source:      "catalog",
			Updated:     "2026-01-01",
			ID:          "products",
			Description: "catalog data",
			TTL:         3600,
		}},
		Entity:        map[string]any{"name": "Example"},
		Policy:        map[string]any{"ai": "allowed"},
		Endpoints:     []map[string]any{{"url": "https://example.com"}},
		Notes:         "hello",
		MarkArtifacts: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.AnsName != "example.com" || res.ManifestID != "m1" || res.ManifestPath != ".well-known/apm.json" || res.SigningInput != "abc" {
		t.Errorf("res = %+v", res)
	}
	if res.Manifest["version"] != float64(1) {
		t.Errorf("manifest = %v", res.Manifest)
	}
	if res.SignWith == nil || res.SignWith.Alg != "ES256" || res.SignWith.Fingerprint != "fp" || res.SignWith.ValidTo != "2027-01-01" {
		t.Errorf("signWith = %+v", res.SignWith)
	}
	if res.HowToSign != "sign it" || res.Note != "hello" {
		t.Errorf("res = %+v", res)
	}
	if len(res.MarkedArtifacts) != 1 || res.MarkedArtifacts[0] != "apm/products.json" {
		t.Errorf("marked = %v", res.MarkedArtifacts)
	}
	if len(res.UnmarkedArtifacts) != 1 || res.UnmarkedArtifacts[0].Path != "apm/data.json" || res.UnmarkedArtifacts[0].Reason != "no comment syntax" {
		t.Errorf("unmarked = %+v", res.UnmarkedArtifacts)
	}
}

func TestHostingPublishManifest(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		hostingReq(t, r, "/hosting/publishManifest/example.com", `{"signature":"sig","manifestId":"m1","artifacts":[{"path":"apm/products.json","name":"Products","type":"schema.org/Product","format":"json"}],"dryRun":true,"entity":{"name":"Example"},"policy":{"ai":"allowed"},"endpoints":[{"url":"https://example.com"}],"notes":"hello"}`)
		io.WriteString(w, `{"status":"SUCCESS","domain":"example.com","ansName":"example.com","manifestUrl":"https://example.com/.well-known/apm.json","verifyUrl":"https://example.com/ans/verify","collections":[{"path":"apm/products.json"}],"note":"published","manifestSha256":"deadbeef"}`)
	})
	res, err := c.Hosting.PublishManifest(context.Background(), "example.com", HostingPublishManifestInput{
		Signature:  "sig",
		ManifestID: "m1",
		Artifacts: []HostingPublishManifestArtifact{{
			Path:   "apm/products.json",
			Name:   "Products",
			Type:   "schema.org/Product",
			Format: "json",
		}},
		DryRun:    true,
		Entity:    map[string]any{"name": "Example"},
		Policy:    map[string]any{"ai": "allowed"},
		Endpoints: []map[string]any{{"url": "https://example.com"}},
		Notes:     "hello",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Domain != "example.com" || res.AnsName != "example.com" || res.ManifestURL != "https://example.com/.well-known/apm.json" || res.VerifyURL != "https://example.com/ans/verify" || res.ManifestSHA256 != "deadbeef" || res.Note != "published" {
		t.Errorf("res = %+v", res)
	}
	if len(res.Collections) != 1 || res.Collections[0]["path"] != "apm/products.json" {
		t.Errorf("collections = %v", res.Collections)
	}
}
