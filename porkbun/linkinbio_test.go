package porkbun

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

const linkInBioTestPage = `{
  "domain":"example.com",
  "url":"https://example.com",
  "delivery":"domain",
  "plan":{"sku":"PIXIELINKS2M1","name":"Free","free":true,"price":0,"interval":null},
  "status":"ACTIVE",
  "isTrial":false,
  "expireDate":null,
  "features":{"maxLinks":50,"scheduling":false,"animation":false,"passcodeProtection":false,"analyticsIds":false,"utmParameters":false,"mailingList":false},
  "linkCount":1,
  "profile":{"title":"Jane Baker","bio":null,"avatarUrl":"https://example.com/avatar.png"},
  "links":[{
    "id":1292105,
    "type":"link",
    "title":"Shop my store",
    "url":"https://example.com/shop",
    "enabled":true,
    "position":1,
    "startDate":null,
    "endDate":null,
    "animation":null,
    "protection":{"type":"code","value":"1234","explanation":null},
    "imageUrl":null
  }],
  "socials":{"location":"top","email":null,"instagram":"janebakes","facebook":null,"tiktok":null,"youtube":null,"twitter":null,"linkedin":null},
  "appearance":{"preset":"classic","fontFamily":null,"buttonStyle":"pill","radius":12,"pageBackgroundMode":"gradient","textAlign":"center","pageBackgroundColor":"#ffffff","pageBackgroundColor2":null,"pageColor":null,"boxBackgroundColor":null,"borderColor":null},
  "settings":{"sensitiveContent":null,"analytics":{"googleAnalyticsId":"G-ABC123","facebookPixelId":null,"twitterPixelId":null,"tikTokPixelId":null,"utmSource":"bio","utmMedium":null},"mailingList":{"enabled":true,"provider":"mailchimp"}},
  "editorUrl":"https://porkbun.com/account/linkinbio"
}`

func linkInBioStrPtr(s string) *string { return &s }

func linkInBioRequestBody(t *testing.T, r *http.Request) map[string]any {
	t.Helper()
	if r.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", r.Method)
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("body not a JSON object: %v", err)
	}
	if m["apikey"] != "pk1_test" || m["secretapikey"] != "sk1_secret" {
		t.Errorf("credentials not injected into body: %v", m)
	}
	return m
}

func linkInBioAssertNullField(t *testing.T, body map[string]any, key string) {
	t.Helper()
	v, ok := body[key]
	if !ok {
		t.Errorf("%s missing from body: %v", key, body)
		return
	}
	if v != nil {
		t.Errorf("%s = %v, want null", key, v)
	}
}

func TestLinkInBioGet(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/get/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	page, err := c.LinkInBio.Get(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if page.Domain != "example.com" || page.URL != "https://example.com" || page.Delivery != "domain" {
		t.Errorf("page = %+v", page)
	}
	if page.Plan.SKU != "PIXIELINKS2M1" || !page.Plan.Free || page.Plan.Interval != nil {
		t.Errorf("plan = %+v", page.Plan)
	}
	if page.Features.MaxLinks != 50 || page.Features.Scheduling || page.ExpireDate != nil {
		t.Errorf("features/expire = %+v / %v", page.Features, page.ExpireDate)
	}
	if page.Profile.Title == nil || *page.Profile.Title != "Jane Baker" || page.Profile.Bio != nil {
		t.Errorf("profile = %+v", page.Profile)
	}
	if len(page.Links) != 1 {
		t.Fatalf("links = %+v", page.Links)
	}
	link := page.Links[0]
	if link.ID != 1292105 || link.Type != "link" || link.Title != "Shop my store" || !link.Enabled || link.Position != 1 {
		t.Errorf("link = %+v", link)
	}
	if link.URL == nil || *link.URL != "https://example.com/shop" {
		t.Errorf("link.URL = %v", link.URL)
	}
	if link.Protection == nil || link.Protection.Type != "code" || link.Protection.Value == nil || *link.Protection.Value != "1234" || link.Protection.Explanation != nil {
		t.Errorf("link.Protection = %+v", link.Protection)
	}
	if link.ImageURL != nil || link.StartDate != nil || link.EndDate != nil || link.Animation != nil {
		t.Errorf("link nullable fields = %+v", link)
	}
	if page.Socials.Location != "top" || page.Socials.Instagram == nil || *page.Socials.Instagram != "janebakes" || page.Socials.Facebook != nil {
		t.Errorf("socials = %+v", page.Socials)
	}
	if page.Appearance.Preset == nil || *page.Appearance.Preset != "classic" || page.Appearance.Radius == nil || *page.Appearance.Radius != 12 || page.Appearance.BoxBackgroundColor != nil {
		t.Errorf("appearance = %+v", page.Appearance)
	}
	if page.Settings.SensitiveContent != nil || page.Settings.Analytics.GoogleAnalyticsID == nil || *page.Settings.Analytics.GoogleAnalyticsID != "G-ABC123" {
		t.Errorf("settings = %+v", page.Settings)
	}
	if page.Settings.Analytics.TikTokPixelID != nil || !page.Settings.MailingList.Enabled || page.Settings.MailingList.Provider == nil || *page.Settings.MailingList.Provider != "mailchimp" {
		t.Errorf("settings analytics/mailingList = %+v", page.Settings)
	}
	if page.EditorURL != "https://porkbun.com/account/linkinbio" {
		t.Errorf("editorUrl = %q", page.EditorURL)
	}
}

func TestLinkInBioCreate(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/create/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, linkInBioRequestBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	page, err := c.LinkInBio.Create(context.Background(), "example.com", LinkInBioCreateInput{
		AgreeToNameserverChange: true,
		DryRun:                  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if page.URL != "https://example.com" {
		t.Errorf("page.URL = %q", page.URL)
	}
	if len(bodies) != 1 {
		t.Fatalf("requests = %d, want 1", len(bodies))
	}
	if bodies[0]["agreeToNameserverChange"] != true || bodies[0]["dryRun"] != true {
		t.Errorf("create body = %v", bodies[0])
	}

	_, err = c.LinkInBio.Create(context.Background(), "example.com", LinkInBioCreateInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	if _, ok := bodies[1]["agreeToNameserverChange"]; ok {
		t.Errorf("agreeToNameserverChange should be omitted: %v", bodies[1])
	}
	if _, ok := bodies[1]["dryRun"]; ok {
		t.Errorf("dryRun should be omitted: %v", bodies[1])
	}
}

func TestLinkInBioUpdateProfile(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/updateProfile/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, linkInBioRequestBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	title := "New title"
	bio := ""
	in := LinkInBioProfileInput{Title: &title, Bio: &bio}
	in.Avatar.SetNull()
	if _, err := c.LinkInBio.UpdateProfile(context.Background(), "example.com", in); err != nil {
		t.Fatal(err)
	}

	avatar := "aGVsbG8="
	in = LinkInBioProfileInput{}
	in.Avatar.SetValue(avatar)
	if _, err := c.LinkInBio.UpdateProfile(context.Background(), "example.com", in); err != nil {
		t.Fatal(err)
	}

	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	if bodies[0]["title"] != "New title" || bodies[0]["bio"] != "" {
		t.Errorf("first body = %v", bodies[0])
	}
	linkInBioAssertNullField(t, bodies[0], "avatar")
	if bodies[1]["avatar"] != avatar {
		t.Errorf("second avatar = %v", bodies[1]["avatar"])
	}
	if _, ok := bodies[1]["title"]; ok {
		t.Errorf("title should be omitted: %v", bodies[1])
	}
	if _, ok := bodies[1]["bio"]; ok {
		t.Errorf("bio should be omitted: %v", bodies[1])
	}
}

func TestLinkInBioAddLink(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/addLink/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","link":{
			"id":55,"type":"featured","title":"Shop my store","url":"https://shop.example","enabled":true,"position":1,
			"startDate":"2026-01-01T00:00:00Z","endDate":null,"animation":"pulse",
			"protection":{"type":"birthday","value":"21","explanation":"Are you 21?"},"imageUrl":null
		},"linkInBio":`+linkInBioTestPage+`}`)
	})

	enabled := false
	in := LinkInBioLinkInput{
		Type:     "featured",
		Title:    "Shop my store",
		URL:      "https://shop.example",
		Enabled:  &enabled,
		Position: "top",
		DryRun:   true,
	}
	in.StartDate.SetValue("2026-01-01")
	in.EndDate.SetValue("2026-02-01")
	in.Animation.SetValue("pulse")
	in.Protection.SetValue(LinkInBioProtection{Type: "birthday", Value: linkInBioStrPtr("21"), Explanation: linkInBioStrPtr("Are you 21?")})

	res, err := c.LinkInBio.AddLink(context.Background(), "example.com", in)
	if err != nil {
		t.Fatal(err)
	}
	if got["type"] != "featured" || got["title"] != "Shop my store" || got["url"] != "https://shop.example" {
		t.Errorf("body = %v", got)
	}
	if got["enabled"] != false || got["position"] != "top" || got["dryRun"] != true {
		t.Errorf("body enabled/position/dryRun = %v", got)
	}
	if got["startDate"] != "2026-01-01" || got["endDate"] != "2026-02-01" || got["animation"] != "pulse" {
		t.Errorf("body scheduling = %v", got)
	}
	prot, ok := got["protection"].(map[string]any)
	if !ok {
		t.Fatalf("protection = %v", got["protection"])
	}
	if prot["type"] != "birthday" || prot["value"] != "21" || prot["explanation"] != "Are you 21?" {
		t.Errorf("protection = %v", prot)
	}
	if res.Link.ID != 55 || res.Link.Type != "featured" || res.Link.Protection == nil || res.Link.Protection.Type != "birthday" {
		t.Errorf("result link = %+v", res.Link)
	}
	if res.LinkInBio.Domain != "example.com" || res.LinkInBio.LinkCount != 1 {
		t.Errorf("result page = %+v", res.LinkInBio)
	}
}

func TestLinkInBioEditLink(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/editLink/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","link":{
			"id":77,"type":"link","title":"Updated","url":null,"enabled":true,"position":2,
			"startDate":null,"endDate":null,"animation":"bounce","protection":null,"imageUrl":null
		},"linkInBio":`+linkInBioTestPage+`}`)
	})

	title := "Updated"
	url := ""
	enabled := true
	in := LinkInBioEditLinkInput{
		ID:      77,
		Title:   &title,
		URL:     &url,
		Enabled: &enabled,
	}
	in.StartDate.SetNull()
	in.Animation.SetValue("bounce")
	in.Protection.SetNull()

	res, err := c.LinkInBio.EditLink(context.Background(), "example.com", in)
	if err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(77) || got["title"] != "Updated" || got["url"] != "" || got["enabled"] != true {
		t.Errorf("body = %v", got)
	}
	linkInBioAssertNullField(t, got, "startDate")
	linkInBioAssertNullField(t, got, "protection")
	if got["animation"] != "bounce" {
		t.Errorf("animation = %v", got["animation"])
	}
	for _, key := range []string{"type", "endDate", "dryRun"} {
		if _, ok := got[key]; ok {
			t.Errorf("%s should be omitted: %v", key, got)
		}
	}
	if res.Link.ID != 77 || res.Link.Title != "Updated" || res.Link.Protection != nil {
		t.Errorf("result link = %+v", res.Link)
	}
	if res.LinkInBio.Domain != "example.com" {
		t.Errorf("result page = %+v", res.LinkInBio)
	}
}

func TestLinkInBioDeleteLink(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/deleteLink/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	page, err := c.LinkInBio.DeleteLink(context.Background(), "example.com", LinkInBioDeleteLinkInput{ID: 88, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if got["id"] != float64(88) || got["dryRun"] != true {
		t.Errorf("body = %v", got)
	}
	if page.Domain != "example.com" {
		t.Errorf("page = %+v", page)
	}
}

func TestLinkInBioReorderLinks(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/reorderLinks/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	page, err := c.LinkInBio.ReorderLinks(context.Background(), "example.com", LinkInBioReorderInput{IDs: []int{3, 1, 2}})
	if err != nil {
		t.Fatal(err)
	}
	ids, ok := got["ids"].([]any)
	if !ok || len(ids) != 3 {
		t.Fatalf("ids = %v", got["ids"])
	}
	if ids[0] != float64(3) || ids[1] != float64(1) || ids[2] != float64(2) {
		t.Errorf("ids order = %v", ids)
	}
	if _, ok := got["dryRun"]; ok {
		t.Errorf("dryRun should be omitted: %v", got)
	}
	if page.Domain != "example.com" {
		t.Errorf("page = %+v", page)
	}
}

func TestLinkInBioUpdateSocials(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/updateSocials/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	in := LinkInBioSocialsInput{
		Location: "bottom",
		Socials: map[string]*string{
			"instagram": linkInBioStrPtr("janebakes"),
			"twitter":   nil,
			"email":     linkInBioStrPtr(""),
		},
	}
	if _, err := c.LinkInBio.UpdateSocials(context.Background(), "example.com", in); err != nil {
		t.Fatal(err)
	}
	if got["location"] != "bottom" {
		t.Errorf("location = %v", got["location"])
	}
	socials, ok := got["socials"].(map[string]any)
	if !ok {
		t.Fatalf("socials = %v", got["socials"])
	}
	if socials["instagram"] != "janebakes" || socials["email"] != "" {
		t.Errorf("socials = %v", socials)
	}
	linkInBioAssertNullField(t, socials, "twitter")
	if _, ok := socials["facebook"]; ok {
		t.Errorf("facebook should be omitted: %v", socials)
	}
}

func TestLinkInBioUpdateAppearance(t *testing.T) {
	var bodies []map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/updateAppearance/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		bodies = append(bodies, linkInBioRequestBody(t, r))
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	in := LinkInBioAppearanceInput{
		DryRun: true,
	}
	in.Preset.SetValue("ocean")
	in.FontFamily.SetValue("lora")
	in.ButtonStyle.SetValue("pill")
	in.Radius.SetValue(16)
	in.PageBackgroundMode.SetValue("gradient")
	in.TextAlign.SetNull()
	in.PageBackgroundColor.SetValue("#111111")
	in.PageBackgroundColor2.SetNull()
	in.BoxBackgroundColor.SetValue("#222222")
	in.BorderColor.SetNull()
	if _, err := c.LinkInBio.UpdateAppearance(context.Background(), "example.com", in); err != nil {
		t.Fatal(err)
	}
	if _, err := c.LinkInBio.UpdateAppearance(context.Background(), "example.com", LinkInBioAppearanceInput{}); err != nil {
		t.Fatal(err)
	}

	if len(bodies) != 2 {
		t.Fatalf("requests = %d, want 2", len(bodies))
	}
	got := bodies[0]
	if got["preset"] != "ocean" || got["fontFamily"] != "lora" || got["buttonStyle"] != "pill" {
		t.Errorf("body = %v", got)
	}
	if got["radius"] != float64(16) || got["pageBackgroundMode"] != "gradient" || got["dryRun"] != true {
		t.Errorf("body radius/mode/dryRun = %v", got)
	}
	if got["pageBackgroundColor"] != "#111111" || got["boxBackgroundColor"] != "#222222" {
		t.Errorf("body colours = %v", got)
	}
	for _, key := range []string{"textAlign", "pageBackgroundColor2", "borderColor"} {
		linkInBioAssertNullField(t, got, key)
	}
	if _, ok := got["pageColor"]; ok {
		t.Errorf("pageColor should be omitted: %v", got)
	}
	for key := range bodies[1] {
		if key != "apikey" && key != "secretapikey" {
			t.Errorf("empty input sent unexpected field %q: %v", key, bodies[1])
		}
	}
}

func TestLinkInBioUpdateSettings(t *testing.T) {
	var got map[string]any
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/linkinbio/updateSettings/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		got = linkInBioRequestBody(t, r)
		io.WriteString(w, `{"status":"SUCCESS","linkInBio":`+linkInBioTestPage+`}`)
	})

	in := LinkInBioSettingsInput{
		Analytics: map[string]string{
			"googleAnalyticsId": "G-ABC123",
			"utmSource":         "bio",
			"facebookPixelId":   "",
		},
		DryRun: true,
	}
	in.SensitiveContent.SetNull()
	if _, err := c.LinkInBio.UpdateSettings(context.Background(), "example.com", in); err != nil {
		t.Fatal(err)
	}
	linkInBioAssertNullField(t, got, "sensitiveContent")
	if got["dryRun"] != true {
		t.Errorf("dryRun = %v", got["dryRun"])
	}
	analytics, ok := got["analytics"].(map[string]any)
	if !ok {
		t.Fatalf("analytics = %v", got["analytics"])
	}
	if analytics["googleAnalyticsId"] != "G-ABC123" || analytics["utmSource"] != "bio" || analytics["facebookPixelId"] != "" {
		t.Errorf("analytics = %v", analytics)
	}
	if _, ok := analytics["utmMedium"]; ok {
		t.Errorf("utmMedium should be omitted: %v", analytics)
	}
}
