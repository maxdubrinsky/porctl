package porkbun

import (
	"context"
	"fmt"
)

type CloudflareService struct {
	client *Client
}

func newCloudflareService(c *Client) *CloudflareService {
	return &CloudflareService{client: c}
}

type CloudflareConnection struct {
	Connected     bool   `json:"connected"`
	CFAccountID   string `json:"cfAccountId,omitempty"`
	CFAccountName string `json:"cfAccountName,omitempty"`
	ConnectURL    string `json:"connectUrl,omitempty"`
	NextStep      string `json:"nextStep,omitempty"`
}

type CloudflareInventoryDomain struct {
	Domain string `json:"domain"`
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
	ZoneID string `json:"zoneId,omitempty"`
}

type CloudflareInventory struct {
	Domains []CloudflareInventoryDomain `json:"domains"`
	Counts  map[string]int              `json:"counts,omitempty"`
}

type CloudflareConnectInput struct {
	Domains []string `json:"domains"`
	DryRun  bool     `json:"dryRun,omitempty"`
}

type CloudflareConnectSummary struct {
	Total         int `json:"total"`
	Queued        int `json:"queued"`
	Skipped       int `json:"skipped"`
	AlreadyQueued int `json:"alreadyQueued"`
}

type CloudflareConnectResult struct {
	Queued        map[string]string        `json:"queued,omitempty"`
	Skipped       map[string]string        `json:"skipped,omitempty"`
	AlreadyQueued map[string]string        `json:"alreadyQueued,omitempty"`
	Summary       CloudflareConnectSummary `json:"summary"`
	Warnings      []string                 `json:"warnings,omitempty"`
}

type CloudflareDisconnectResult struct {
	Disconnected bool     `json:"disconnected,omitempty"`
	Message      string   `json:"message,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
}

type CloudflareMove struct {
	Domain              string   `json:"domain"`
	Status              string   `json:"status"`
	Message             string   `json:"message,omitempty"`
	ZoneID              string   `json:"zoneId,omitempty"`
	CFAccountID         string   `json:"cfAccountId,omitempty"`
	PreviousNameservers []string `json:"previousNameservers,omitempty"`
	AssignedNameservers []string `json:"assignedNameservers,omitempty"`
	QueuedAt            string   `json:"queuedAt,omitempty"`
	UpdatedAt           string   `json:"updatedAt,omitempty"`
	CompletedAt         string   `json:"completedAt,omitempty"`
}

type CloudflareQueue struct {
	Queue  []CloudflareMove `json:"queue"`
	Counts map[string]int   `json:"counts,omitempty"`
}

type CloudflarePreviewRecord struct {
	Type     string         `json:"type"`
	Name     string         `json:"name"`
	Content  string         `json:"content,omitempty"`
	TTL      FlexInt        `json:"ttl,omitempty"`
	Priority FlexInt        `json:"priority,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	Reason   string         `json:"reason,omitempty"`
}

type CloudflarePreview struct {
	Domain  string                    `json:"domain,omitempty"`
	Records []CloudflarePreviewRecord `json:"records"`
	Skipped []CloudflarePreviewRecord `json:"skipped"`
}

type CloudflareRecord struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Type      string         `json:"type"`
	Content   string         `json:"content"`
	TTL       FlexInt        `json:"ttl"`
	Priority  FlexInt        `json:"priority"`
	Proxied   FlexBool       `json:"proxied"`
	Proxiable FlexBool       `json:"proxiable"`
	Comment   string         `json:"comment,omitempty"`
	Data      map[string]any `json:"data,omitempty"`
}

type CloudflareRecordInput struct {
	Type     string         `json:"type,omitempty"`
	Name     string         `json:"name,omitempty"`
	Content  string         `json:"content,omitempty"`
	TTL      *int           `json:"ttl,omitempty"`
	Priority *int           `json:"priority,omitempty"`
	Proxied  *bool          `json:"proxied,omitempty"`
	Comment  *string        `json:"comment,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
	DryRun   bool           `json:"dryRun,omitempty"`
}

type CloudflareRecordResult struct {
	CloudflareRecord
	Previous *CloudflareRecord `json:"previous,omitempty"`
	Warnings []string          `json:"warnings,omitempty"`
}

type CloudflareZoneInfo struct {
	ID          string   `json:"id"`
	Name        string   `json:"name,omitempty"`
	Status      string   `json:"status"`
	Paused      FlexBool `json:"paused"`
	Nameservers []string `json:"nameservers,omitempty"`
	ActivatedOn string   `json:"activatedOn,omitempty"`
}

type CloudflareZone struct {
	Zone               CloudflareZoneInfo `json:"zone"`
	PublicNameservers  []string           `json:"publicNameservers,omitempty"`
	NameserversDrifted FlexBool           `json:"nameserversDrifted"`
}

type CloudflareZoneSettings struct {
	SSL                    string   `json:"ssl"`
	AlwaysUseHTTPS         string   `json:"always_use_https"`
	AutomaticHTTPSRewrites string   `json:"automatic_https_rewrites"`
	MinTLSVersion          string   `json:"min_tls_version"`
	DevelopmentMode        string   `json:"development_mode"`
	CacheLevel             string   `json:"cache_level"`
	Warnings               []string `json:"warnings,omitempty"`
}

type CloudflareZoneSettingsInput struct {
	SSL                    string `json:"ssl,omitempty"`
	AlwaysUseHTTPS         string `json:"always_use_https,omitempty"`
	AutomaticHTTPSRewrites string `json:"automatic_https_rewrites,omitempty"`
	MinTLSVersion          string `json:"min_tls_version,omitempty"`
	DevelopmentMode        string `json:"development_mode,omitempty"`
	CacheLevel             string `json:"cache_level,omitempty"`
	DryRun                 bool   `json:"dryRun,omitempty"`
}

type CloudflareZoneSettingsUpdate struct {
	Applied  map[string]string `json:"applied,omitempty"`
	Failed   map[string]string `json:"failed,omitempty"`
	Warnings []string          `json:"warnings,omitempty"`
}

type CloudflareProxyInput struct {
	Enabled bool     `json:"enabled"`
	Records []string `json:"records,omitempty"`
	DryRun  bool     `json:"dryRun,omitempty"`
}

type CloudflareProxyApplied struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

type CloudflareProxySkipped struct {
	ID     string `json:"id,omitempty"`
	Name   string `json:"name"`
	Type   string `json:"type,omitempty"`
	Reason string `json:"reason"`
}

type CloudflareProxyResult struct {
	Applied  []CloudflareProxyApplied `json:"applied,omitempty"`
	Skipped  []CloudflareProxySkipped `json:"skipped,omitempty"`
	Warnings []string                 `json:"warnings,omitempty"`
}

func cloudflareDryRunBody(dryRun bool) any {
	if !dryRun {
		return nil
	}
	return map[string]any{"dryRun": true}
}

func (s *CloudflareService) Connect(ctx context.Context, in CloudflareConnectInput) (*CloudflareConnectResult, error) {
	var r struct {
		apiStatus
		Queued        map[string]string        `json:"queued"`
		Skipped       map[string]string        `json:"skipped"`
		AlreadyQueued map[string]string        `json:"alreadyQueued"`
		Summary       CloudflareConnectSummary `json:"summary"`
	}
	if err := s.client.do(ctx, "/cloudflare/connect", in, &r); err != nil {
		return nil, err
	}
	return &CloudflareConnectResult{
		Queued:        r.Queued,
		Skipped:       r.Skipped,
		AlreadyQueued: r.AlreadyQueued,
		Summary:       r.Summary,
		Warnings:      r.Warnings,
	}, nil
}

func (s *CloudflareService) Disconnect(ctx context.Context, dryRun bool) (*CloudflareDisconnectResult, error) {
	var r struct {
		apiStatus
		Disconnected bool `json:"disconnected"`
	}
	if err := s.client.do(ctx, "/cloudflare/disconnect", cloudflareDryRunBody(dryRun), &r); err != nil {
		return nil, err
	}
	return &CloudflareDisconnectResult{
		Disconnected: r.Disconnected,
		Message:      r.Message,
		Warnings:     r.Warnings,
	}, nil
}

func (s *CloudflareService) GetConnection(ctx context.Context) (*CloudflareConnection, error) {
	var r struct {
		apiStatus
		CloudflareConnection
	}
	if err := s.client.doGet(ctx, "/cloudflare/getConnection", nil, &r); err != nil {
		return nil, err
	}
	return &r.CloudflareConnection, nil
}

func (s *CloudflareService) Inventory(ctx context.Context) (*CloudflareInventory, error) {
	var r struct {
		apiStatus
		Domains []CloudflareInventoryDomain `json:"domains"`
		Counts  map[string]int              `json:"counts"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/inventory", nil, &r); err != nil {
		return nil, err
	}
	return &CloudflareInventory{Domains: r.Domains, Counts: r.Counts}, nil
}

func (s *CloudflareService) Preview(ctx context.Context, domain string) (*CloudflarePreview, error) {
	var r struct {
		apiStatus
		Domain  string                    `json:"domain"`
		Records []CloudflarePreviewRecord `json:"records"`
		Skipped []CloudflarePreviewRecord `json:"skipped"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/preview/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &CloudflarePreview{Domain: r.Domain, Records: r.Records, Skipped: r.Skipped}, nil
}

func (s *CloudflareService) Retry(ctx context.Context, domain string, dryRun bool) (*CloudflareMove, []string, error) {
	var r struct {
		apiStatus
		Queue CloudflareMove `json:"queue"`
	}
	if err := s.client.do(ctx, "/cloudflare/retry/"+seg(domain), cloudflareDryRunBody(dryRun), &r); err != nil {
		return nil, nil, err
	}
	return &r.Queue, r.Warnings, nil
}

func (s *CloudflareService) Rollback(ctx context.Context, domain string, dryRun bool) (*CloudflareMove, []string, error) {
	var r struct {
		apiStatus
		Queue CloudflareMove `json:"queue"`
	}
	if err := s.client.do(ctx, "/cloudflare/rollback/"+seg(domain), cloudflareDryRunBody(dryRun), &r); err != nil {
		return nil, nil, err
	}
	return &r.Queue, r.Warnings, nil
}

func (s *CloudflareService) Get(ctx context.Context, domain string) (*CloudflareMove, error) {
	var r struct {
		apiStatus
		Queue CloudflareMove `json:"queue"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/get/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r.Queue, nil
}

func (s *CloudflareService) GetQueue(ctx context.Context) (*CloudflareQueue, error) {
	var r struct {
		apiStatus
		Queue  []CloudflareMove `json:"queue"`
		Counts map[string]int   `json:"counts"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/getQueue", nil, &r); err != nil {
		return nil, err
	}
	return &CloudflareQueue{Queue: r.Queue, Counts: r.Counts}, nil
}

func (s *CloudflareService) GetRecords(ctx context.Context, domain string) ([]CloudflareRecord, error) {
	var r struct {
		apiStatus
		Records []CloudflareRecord `json:"records"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/getRecords/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.Records, nil
}

func (s *CloudflareService) GetZone(ctx context.Context, domain string) (*CloudflareZone, error) {
	var r struct {
		apiStatus
		Zone               CloudflareZoneInfo `json:"zone"`
		PublicNameservers  []string           `json:"publicNameservers"`
		NameserversDrifted FlexBool           `json:"nameserversDrifted"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/getZone/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &CloudflareZone{
		Zone:               r.Zone,
		PublicNameservers:  r.PublicNameservers,
		NameserversDrifted: r.NameserversDrifted,
	}, nil
}

func (s *CloudflareService) GetZoneSettings(ctx context.Context, domain string) (*CloudflareZoneSettings, error) {
	var r struct {
		apiStatus
		SSL                    string `json:"ssl"`
		AlwaysUseHTTPS         string `json:"always_use_https"`
		AutomaticHTTPSRewrites string `json:"automatic_https_rewrites"`
		MinTLSVersion          string `json:"min_tls_version"`
		DevelopmentMode        string `json:"development_mode"`
		CacheLevel             string `json:"cache_level"`
	}
	if err := s.client.doGet(ctx, "/cloudflare/getZoneSettings/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &CloudflareZoneSettings{
		SSL:                    r.SSL,
		AlwaysUseHTTPS:         r.AlwaysUseHTTPS,
		AutomaticHTTPSRewrites: r.AutomaticHTTPSRewrites,
		MinTLSVersion:          r.MinTLSVersion,
		DevelopmentMode:        r.DevelopmentMode,
		CacheLevel:             r.CacheLevel,
		Warnings:               r.Warnings,
	}, nil
}

func (s *CloudflareService) SetZoneSettings(ctx context.Context, domain string, in CloudflareZoneSettingsInput) (*CloudflareZoneSettingsUpdate, error) {
	var r struct {
		apiStatus
		Applied map[string]string `json:"applied"`
		Failed  map[string]string `json:"failed"`
	}
	if err := s.client.do(ctx, "/cloudflare/setZoneSettings/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &CloudflareZoneSettingsUpdate{Applied: r.Applied, Failed: r.Failed, Warnings: r.Warnings}, nil
}

func (s *CloudflareService) SetProxy(ctx context.Context, domain string, in CloudflareProxyInput) (*CloudflareProxyResult, error) {
	var r struct {
		apiStatus
		Applied []CloudflareProxyApplied `json:"applied"`
		Skipped []CloudflareProxySkipped `json:"skipped"`
	}
	if err := s.client.do(ctx, "/cloudflare/setProxy/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &CloudflareProxyResult{Applied: r.Applied, Skipped: r.Skipped, Warnings: r.Warnings}, nil
}

func cloudflareRecordResult(r cloudflareRecordEnvelope) *CloudflareRecordResult {
	rec := r.CloudflareRecord
	if r.Record != nil {
		rec = *r.Record
	}
	return &CloudflareRecordResult{CloudflareRecord: rec, Previous: r.Previous, Warnings: r.Warnings}
}

type cloudflareRecordEnvelope struct {
	apiStatus
	CloudflareRecord
	Record   *CloudflareRecord `json:"record,omitempty"`
	Previous *CloudflareRecord `json:"previous,omitempty"`
}

func (s *CloudflareService) CreateRecord(ctx context.Context, domain string, in CloudflareRecordInput) (*CloudflareRecordResult, error) {
	if in.Type == "" {
		return nil, fmt.Errorf("porkbun: record type is required")
	}
	var r cloudflareRecordEnvelope
	if err := s.client.do(ctx, "/cloudflare/createRecord/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return cloudflareRecordResult(r), nil
}

func (s *CloudflareService) EditRecord(ctx context.Context, domain, recordID string, in CloudflareRecordInput) (*CloudflareRecordResult, error) {
	var r cloudflareRecordEnvelope
	if err := s.client.do(ctx, "/cloudflare/editRecord/"+seg(domain)+"/"+seg(recordID), in, &r); err != nil {
		return nil, err
	}
	return cloudflareRecordResult(r), nil
}

func (s *CloudflareService) DeleteRecord(ctx context.Context, domain, recordID string, dryRun bool) (*CloudflareRecordResult, error) {
	var r cloudflareRecordEnvelope
	if err := s.client.do(ctx, "/cloudflare/deleteRecord/"+seg(domain)+"/"+seg(recordID), cloudflareDryRunBody(dryRun), &r); err != nil {
		return nil, err
	}
	return cloudflareRecordResult(r), nil
}
