package porkbun

import "context"

type APIKeyService struct {
	client *Client
}

func newAPIKeyService(c *Client) *APIKeyService {
	return &APIKeyService{client: c}
}

type ClaimResult struct {
	apiStatus
	APIKey       string  `json:"apikey"`
	SecretAPIKey string  `json:"secretapikey"`
	Domain       string  `json:"domain"`
	Permissions  string  `json:"permissions"`
	Product      string  `json:"product"`
	AccessUntil  *string `json:"accessUntil"`
}

func (s *APIKeyService) Claim(ctx context.Context, shareToken string) (*ClaimResult, error) {
	var r ClaimResult
	if err := s.client.do(ctx, "/apikey/claim", map[string]any{"shareToken": shareToken}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type RevokedKey struct {
	Title        string `json:"title"`
	APIKey       string `json:"apikey"`
	ConnectedApp bool   `json:"connectedApp"`
}

type RevokeResult struct {
	apiStatus
	Revoked RevokedKey `json:"revoked"`
}

func (s *APIKeyService) Revoke(ctx context.Context, dryRun bool) (*RevokeResult, error) {
	body := struct {
		Confirm string `json:"confirm"`
		DryRun  bool   `json:"dryRun,omitempty"`
	}{Confirm: "revoke", DryRun: dryRun}
	var r RevokeResult
	if err := s.client.do(ctx, "/apikey/revoke", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type RevokeShareResult struct {
	apiStatus
	ID int `json:"id"`
}

func (s *APIKeyService) RevokeShare(ctx context.Context, id int, dryRun bool) (*RevokeShareResult, error) {
	body := struct {
		ID     int  `json:"id"`
		DryRun bool `json:"dryRun,omitempty"`
	}{ID: id, DryRun: dryRun}
	var r RevokeShareResult
	if err := s.client.do(ctx, "/apikey/revokeShare", body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type ShareInput struct {
	Domain      string `json:"domain"`
	SharedWith  string `json:"sharedWith"`
	ClaimHours  int    `json:"claimHours,omitempty"`
	AccessHours int    `json:"accessHours,omitempty"`
	DryRun      bool   `json:"dryRun,omitempty"`
}

type ShareResult struct {
	apiStatus
	ShareID     int    `json:"shareId"`
	Domain      string `json:"domain"`
	SharedWith  string `json:"sharedWith"`
	ApproveURL  string `json:"approveUrl"`
	Expires     string `json:"expires"`
	AccessHours *int   `json:"accessHours"`
}

func (s *APIKeyService) Share(ctx context.Context, in ShareInput) (*ShareResult, error) {
	var r ShareResult
	if err := s.client.do(ctx, "/apikey/share", in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

type Share struct {
	ID            int     `json:"id"`
	Domain        string  `json:"domain"`
	SharedWith    string  `json:"sharedWith"`
	Permissions   string  `json:"permissions"`
	Status        string  `json:"status"`
	Created       string  `json:"created"`
	Expires       *string `json:"expires"`
	Approved      *string `json:"approved"`
	Claimed       *string `json:"claimed"`
	ClaimedVia    *string `json:"claimedVia"`
	ShareURL      string  `json:"shareUrl,omitempty"`
	ShareURLNote  string  `json:"shareUrlNote,omitempty"`
	QRCodeURL     string  `json:"qrCodeUrl,omitempty"`
	ShareCode     string  `json:"shareCode,omitempty"`
	HandoffPrompt string  `json:"handoffPrompt,omitempty"`
	AccessHours   *int    `json:"accessHours"`
	AccessUntil   *string `json:"accessUntil"`
}

func (s *APIKeyService) Shares(ctx context.Context) ([]Share, error) {
	var r struct {
		apiStatus
		Shares []Share `json:"shares"`
	}
	if err := s.client.do(ctx, "/apikey/shares", nil, &r); err != nil {
		return nil, err
	}
	return r.Shares, nil
}
