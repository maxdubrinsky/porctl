package porkbun

import (
	"context"
	"net/url"
	"strconv"
)

type RestorePoint struct {
	ID          FlexInt  `json:"id"`
	TakenAt     string   `json:"takenAt"`
	Reason      string   `json:"reason"`
	Source      string   `json:"source"`
	RecordCount FlexInt  `json:"recordCount"`
	MatchesLive FlexBool `json:"matchesLive"`
}

type HistoryResult struct {
	Domain        string         `json:"domain"`
	RestorePoints []RestorePoint `json:"restorePoints"`
}

type Snapshot struct {
	ID      FlexInt `json:"id"`
	TakenAt string  `json:"takenAt"`
	Reason  string  `json:"reason"`
}

type HistoryRecord struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Content string   `json:"content"`
	TTL     FlexInt  `json:"ttl"`
	Prio    *FlexInt `json:"prio"`
}

type DiffResult struct {
	Domain   string          `json:"domain"`
	Snapshot Snapshot        `json:"snapshot"`
	Missing  []HistoryRecord `json:"missing"`
	Extra    []HistoryRecord `json:"extra"`
	InSync   FlexBool        `json:"inSync"`
}

type PreflightCheck struct {
	ID         string   `json:"id"`
	Severity   string   `json:"severity"`
	OK         FlexBool `json:"ok"`
	Title      string   `json:"title"`
	Detail     string   `json:"detail"`
	NextAction string   `json:"next_action,omitempty"`
}

type PreflightResult struct {
	Domain   string           `json:"domain"`
	Intent   string           `json:"intent"`
	Safe     FlexBool         `json:"safe"`
	Blockers []string         `json:"blockers"`
	Warnings []string         `json:"warnings"`
	Checks   []PreflightCheck `json:"checks"`
}

type DNSRecordInput struct {
	Name    string   `json:"name,omitempty"`
	Type    string   `json:"type"`
	Content string   `json:"content"`
	TTL     FlexInt  `json:"ttl,omitempty"`
	Prio    *FlexInt `json:"prio,omitempty"`
}

type ImportInput struct {
	Records []DNSRecordInput `json:"records,omitempty"`
	DryRun  bool             `json:"dryRun,omitempty"`
}

type ImportFailure struct {
	Name    string `json:"name,omitempty"`
	Type    string `json:"type,omitempty"`
	Content string `json:"content,omitempty"`
	Reason  string `json:"reason,omitempty"`
}

type ImportResult struct {
	Domain   string          `json:"domain"`
	Created  FlexInt         `json:"created"`
	Skipped  FlexInt         `json:"skipped"`
	Failed   FlexInt         `json:"failed"`
	Failures []ImportFailure `json:"failures,omitempty"`
	Warnings []string        `json:"warnings,omitempty"`
}

type RestoreInput struct {
	SnapshotID int  `json:"snapshotId"`
	Prune      bool `json:"prune,omitempty"`
	DryRun     bool `json:"dryRun,omitempty"`
}

type RestoreFailure struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Reason string `json:"reason"`
}

type RestoreResult struct {
	Domain               string           `json:"domain"`
	RestoredFrom         FlexInt          `json:"restoredFrom"`
	PreviousStateSavedAs *FlexInt         `json:"previousStateSavedAs"`
	Restored             FlexInt          `json:"restored"`
	Removed              FlexInt          `json:"removed"`
	Failed               []RestoreFailure `json:"failed,omitempty"`
	Warnings             []string         `json:"warnings,omitempty"`
}

type ScanResult struct {
	Domain      string           `json:"domain"`
	RecordCount FlexInt          `json:"recordCount"`
	Records     []DNSRecordInput `json:"records"`
}

func (s *DNSService) History(ctx context.Context, domain string) (*HistoryResult, error) {
	var r HistoryResult
	if err := s.client.do(ctx, "/dns/history/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *DNSService) Diff(ctx context.Context, domain string, snapshotID int) (*DiffResult, error) {
	var r DiffResult
	if err := s.client.do(ctx, "/dns/diff/"+seg(domain)+"/"+strconv.Itoa(snapshotID), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *DNSService) Preflight(ctx context.Context, domain, intent string) (*PreflightResult, error) {
	path := "/dns/preflight/" + seg(domain)
	if intent != "" {
		path += "?intent=" + url.QueryEscape(intent)
	}
	var r PreflightResult
	if err := s.client.do(ctx, path, nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *DNSService) Scan(ctx context.Context, domain string) (*ScanResult, error) {
	var r ScanResult
	if err := s.client.do(ctx, "/dns/scan/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *DNSService) Import(ctx context.Context, domain string, in ImportInput) (*ImportResult, error) {
	var r ImportResult
	if err := s.client.do(ctx, "/dns/import/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *DNSService) Restore(ctx context.Context, domain string, in RestoreInput) (*RestoreResult, error) {
	var r RestoreResult
	if err := s.client.do(ctx, "/dns/restore/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
