package porkbun

import (
	"context"
	"net/url"
)

type HostingService struct {
	client *Client
}

func newHostingService(c *Client) *HostingService {
	return &HostingService{client: c}
}

type HostingCost struct {
	Amount    int    `json:"amount"`
	Formatted string `json:"formatted"`
	Interval  string `json:"interval"`
}

type Hosting struct {
	Domain        string            `json:"domain,omitempty"`
	Product       string            `json:"product,omitempty"`
	Status        string            `json:"status,omitempty"`
	Plan          string            `json:"plan,omitempty"`
	Server        string            `json:"server,omitempty"`
	IsTrial       bool              `json:"isTrial,omitempty"`
	AutoRenew     bool              `json:"autoRenew,omitempty"`
	ExpireDate    string            `json:"expireDate,omitempty"`
	PendingRetire bool              `json:"pendingRetire,omitempty"`
	Cost          map[string]any    `json:"cost,omitempty"`
	WordPress     *HostingWordPress `json:"wordpress,omitempty"`
}

type HostingWordPress struct {
	RestURL  string                `json:"restUrl,omitempty"`
	AdminURL string                `json:"adminUrl,omitempty"`
	Site     *HostingWordPressSite `json:"site,omitempty"`
}

type HostingWordPressSite struct {
	SiteID               int                      `json:"siteId,omitempty"`
	PHPVersion           string                   `json:"phpVersion,omitempty"`
	AvailablePHPVersions []string                 `json:"availablePhpVersions,omitempty"`
	WordPressVersion     string                   `json:"wordPressVersion,omitempty"`
	SSL                  *HostingWordPressSSL     `json:"ssl,omitempty"`
	Storage              *HostingWordPressStorage `json:"storage,omitempty"`
	SearchVisibility     *HostingSearchVisibility `json:"searchVisibility,omitempty"`
	Staging              *HostingStagingSummary   `json:"staging,omitempty"`
	Operations           []HostingOperation       `json:"operations,omitempty"`
}

type HostingWordPressSSL struct {
	Issued    bool   `json:"issued"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

type HostingWordPressStorage struct {
	UsedBytes   int64   `json:"usedBytes,omitempty"`
	QuotaBytes  int64   `json:"quotaBytes,omitempty"`
	PercentUsed float64 `json:"percentUsed,omitempty"`
	Note        string  `json:"note,omitempty"`
}

type HostingSearchVisibility struct {
	Visible   bool   `json:"visible"`
	CheckedAt string `json:"checkedAt,omitempty"`
}

type HostingStagingSummary struct {
	URL            string `json:"url,omitempty"`
	Status         string `json:"status,omitempty"`
	Operation      string `json:"operation,omitempty"`
	OperationState string `json:"operationState,omitempty"`
}

type HostingOperation struct {
	ID        int    `json:"id,omitempty"`
	Type      string `json:"type,omitempty"`
	Target    string `json:"target,omitempty"`
	State     string `json:"state,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
	Error     string `json:"error,omitempty"`
}

type HostingPlan struct {
	Product        string         `json:"product"`
	Plan           string         `json:"plan"`
	SKU            string         `json:"sku"`
	Interval       string         `json:"interval"`
	Price          int            `json:"price"`
	PriceFormatted string         `json:"priceFormatted"`
	TrialDays      int            `json:"trialDays"`
	Name           string         `json:"name"`
	Features       map[string]any `json:"features,omitempty"`
	ProductName    string         `json:"productName"`
	DisplayName    string         `json:"displayName"`
	BestFor        string         `json:"bestFor"`
	FeaturesText   []string       `json:"featuresText,omitempty"`
}

type HostingBackupListInput struct {
	Staging bool   `json:"staging,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Type    string `json:"type,omitempty"`
}

type HostingBackup struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	OnDemand  bool   `json:"onDemand"`
	CreatedAt string `json:"createdAt"`
	Bytes     *int64 `json:"bytes"`
}

type HostingBackupList struct {
	apiStatus
	Domain    string          `json:"domain,omitempty"`
	Target    string          `json:"target,omitempty"`
	Backups   []HostingBackup `json:"backups"`
	Count     int             `json:"count"`
	Total     int             `json:"total"`
	Retention string          `json:"retention,omitempty"`
}

type HostingCreateInput struct {
	SKU                     string `json:"sku"`
	AcknowledgedCost        int    `json:"acknowledgedCost"`
	AgreeToTerms            string `json:"agreeToTerms"`
	AgreeToNameserverChange bool   `json:"agreeToNameserverChange,omitempty"`
	ConfirmDNSChanges       bool   `json:"confirmDnsChanges,omitempty"`
	PayWith                 string `json:"payWith,omitempty"`
	USDCCheckoutID          string `json:"usdcCheckoutId,omitempty"`
	CardPaymentID           string `json:"cardPaymentId,omitempty"`
	DryRun                  bool   `json:"dryRun,omitempty"`
}

type HostingProvisioned struct {
	Domain      string  `json:"domain"`
	Product     string  `json:"product"`
	Plan        string  `json:"plan"`
	Server      string  `json:"server"`
	Status      string  `json:"status"`
	Trial       bool    `json:"trial"`
	TrialEndsAt *string `json:"trialEndsAt,omitempty"`
	AutoRenew   bool    `json:"autoRenew"`
	SKU         string  `json:"sku"`
}

type HostingCreateResult struct {
	apiStatus
	OrderID int                 `json:"orderId"`
	Hosting *HostingProvisioned `json:"hosting,omitempty"`
	Charged int                 `json:"charged"`
	Cost    *HostingCost        `json:"cost,omitempty"`
}

type HostingDeleteInput struct {
	Confirm string `json:"confirm"`
	DryRun  bool   `json:"dryRun,omitempty"`
}

type HostingAutoRenewResult struct {
	apiStatus
	Domain     string       `json:"domain,omitempty"`
	Product    string       `json:"product,omitempty"`
	AutoRenew  bool         `json:"autoRenew"`
	IsTrial    bool         `json:"isTrial,omitempty"`
	ExpireDate string       `json:"expireDate,omitempty"`
	Cost       *HostingCost `json:"cost,omitempty"`
}

type HostingCreateBackupInput struct {
	Staging bool `json:"staging,omitempty"`
	DryRun  bool `json:"dryRun,omitempty"`
}

type HostingDeleteBackupInput struct {
	ID      string `json:"id"`
	Staging bool   `json:"staging,omitempty"`
	DryRun  bool   `json:"dryRun,omitempty"`
}

type HostingRestoreBackupInput struct {
	FSID    string `json:"fsId"`
	DBID    string `json:"dbId"`
	Staging bool   `json:"staging,omitempty"`
	DryRun  bool   `json:"dryRun,omitempty"`
}

type HostingOperationState struct {
	Type  string `json:"type,omitempty"`
	State string `json:"state,omitempty"`
}

type HostingRestoreOperation struct {
	ID    int    `json:"id,omitempty"`
	Type  string `json:"type,omitempty"`
	State string `json:"state,omitempty"`
}

type HostingRestoreResult struct {
	apiStatus
	Domain    string                   `json:"domain,omitempty"`
	Target    string                   `json:"target,omitempty"`
	Operation *HostingRestoreOperation `json:"operation,omitempty"`
}

type HostingActionResult struct {
	apiStatus
	Domain    string                 `json:"domain,omitempty"`
	Operation *HostingOperationState `json:"operation,omitempty"`
}

type HostingBackupRef struct {
	Files    string `json:"files,omitempty"`
	Database string `json:"database,omitempty"`
}

type HostingPasswordProtection struct {
	Enabled  bool   `json:"enabled"`
	Password string `json:"password,omitempty"`
}

type HostingStagingOutbound struct {
	GuardInstalled   bool `json:"guardInstalled"`
	BlockEmail       bool `json:"blockEmail,omitempty"`
	BlockAPIRequests bool `json:"blockApiRequests,omitempty"`
}

type HostingStagingSSL struct {
	Issued bool `json:"issued"`
}

type HostingStaging struct {
	URL                string                     `json:"url,omitempty"`
	Status             string                     `json:"status,omitempty"`
	Operation          string                     `json:"operation,omitempty"`
	OperationState     string                     `json:"operationState,omitempty"`
	BuiltFromBackup    *HostingBackupRef          `json:"builtFromBackup,omitempty"`
	PasswordProtection *HostingPasswordProtection `json:"passwordProtection,omitempty"`
	Outbound           *HostingStagingOutbound    `json:"outbound,omitempty"`
	Environment        string                     `json:"environment,omitempty"`
	SSL                *HostingStagingSSL         `json:"ssl,omitempty"`
	CreatedAt          string                     `json:"createdAt,omitempty"`
}

type HostingStagingResponse struct {
	apiStatus
	Domain  string          `json:"domain,omitempty"`
	Staging *HostingStaging `json:"staging,omitempty"`
}

type HostingStagingBuildInput struct {
	FSID   string `json:"fsId,omitempty"`
	DBID   string `json:"dbId,omitempty"`
	DryRun bool   `json:"dryRun,omitempty"`
}

type HostingStagingGateInput struct {
	Enabled  *bool  `json:"enabled,omitempty"`
	Password string `json:"password,omitempty"`
	DryRun   bool   `json:"dryRun,omitempty"`
}

type HostingStagingGateResult struct {
	apiStatus
	Domain             string                     `json:"domain,omitempty"`
	PasswordProtection *HostingPasswordProtection `json:"passwordProtection,omitempty"`
}

type HostingStagingGuardInput struct {
	BlockEmail       *bool `json:"blockEmail,omitempty"`
	BlockAPIRequests *bool `json:"blockApiRequests,omitempty"`
	DryRun           bool  `json:"dryRun,omitempty"`
}

type HostingFilesResult struct {
	apiStatus
	Path  string   `json:"path,omitempty"`
	Files []string `json:"files"`
}

type HostingDeployFile struct {
	Path    string  `json:"path"`
	Content *string `json:"content,omitempty"`
	Text    *string `json:"text,omitempty"`
}

type HostingDeploySkipped struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type HostingDeployResult struct {
	apiStatus
	Deployed []string               `json:"deployed"`
	Skipped  []HostingDeploySkipped `json:"skipped,omitempty"`
}

type HostingGetFileInput struct {
	Path  string   `json:"path,omitempty"`
	Paths []string `json:"paths,omitempty"`
}

type HostingFile struct {
	Path    string `json:"path"`
	Size    int64  `json:"size,omitempty"`
	Text    string `json:"text,omitempty"`
	Content string `json:"content,omitempty"`
	Error   string `json:"error,omitempty"`
}

type HostingDirCreateResult struct {
	apiStatus
	Created string `json:"created"`
}

type HostingDeleteFileInput struct {
	Path      string `json:"path"`
	Recursive bool   `json:"recursive,omitempty"`
}

type HostingFileDeleteResult struct {
	apiStatus
	Deleted       string `json:"deleted"`
	AlreadyAbsent bool   `json:"alreadyAbsent,omitempty"`
}

type HostingWPCredentialsCreateInput struct {
	Role                  string `json:"role,omitempty"`
	AcknowledgeFullAccess bool   `json:"acknowledgeFullAccess,omitempty"`
	Name                  string `json:"name,omitempty"`
	DryRun                bool   `json:"dryRun,omitempty"`
}

type HostingWPCreatedCredentials struct {
	UUID                string `json:"uuid,omitempty"`
	Username            string `json:"username"`
	ApplicationPassword string `json:"applicationPassword"`
	Role                string `json:"role"`
	Name                string `json:"name"`
	RestURL             string `json:"restUrl"`
	Authorization       string `json:"authorization"`
}

type HostingWPCredentialsResult struct {
	apiStatus
	Credentials *HostingWPCreatedCredentials `json:"credentials,omitempty"`
}

type HostingWPCredential struct {
	UUID     string `json:"uuid"`
	WPUser   string `json:"wpUser"`
	Name     string `json:"name"`
	Created  string `json:"created"`
	LastUsed string `json:"lastUsed"`
}

type HostingWPCredentialList struct {
	apiStatus
	WPUser      string                `json:"wpUser,omitempty"`
	WPUsers     []string              `json:"wpUsers,omitempty"`
	Credentials []HostingWPCredential `json:"credentials"`
}

type HostingWPCredentialsRevokeInput struct {
	UUID   string `json:"uuid,omitempty"`
	All    bool   `json:"all,omitempty"`
	WPUser string `json:"wpUser,omitempty"`
	DryRun bool   `json:"dryRun,omitempty"`
}

type HostingWPCredentialsRevokeResult struct {
	apiStatus
	Revoked string   `json:"revoked,omitempty"`
	WPUsers []string `json:"wpUsers,omitempty"`
}

type HostingWPRequestInput struct {
	Method                string         `json:"method,omitempty"`
	Path                  string         `json:"path"`
	Query                 map[string]any `json:"query,omitempty"`
	Body                  map[string]any `json:"body,omitempty"`
	Embed                 bool           `json:"embed,omitempty"`
	AsAdministrator       bool           `json:"asAdministrator,omitempty"`
	AcknowledgeFullAccess bool           `json:"acknowledgeFullAccess,omitempty"`
	DryRun                bool           `json:"dryRun,omitempty"`
}

type HostingWPResponse struct {
	apiStatus
	HTTPStatus int    `json:"httpStatus,omitempty"`
	ActsAs     string `json:"actsAs,omitempty"`
	Data       any    `json:"data,omitempty"`
	Total      int    `json:"total,omitempty"`
	TotalPages int    `json:"totalPages,omitempty"`
}

type HostingWPMediaInput struct {
	URL                   string `json:"url,omitempty"`
	Data                  string `json:"data,omitempty"`
	Filename              string `json:"filename,omitempty"`
	Title                 string `json:"title,omitempty"`
	AltText               string `json:"altText,omitempty"`
	Caption               string `json:"caption,omitempty"`
	PostID                int    `json:"postId,omitempty"`
	AsAdministrator       bool   `json:"asAdministrator,omitempty"`
	AcknowledgeFullAccess bool   `json:"acknowledgeFullAccess,omitempty"`
	DryRun                bool   `json:"dryRun,omitempty"`
}

type HostingMedia struct {
	ID       int    `json:"id"`
	URL      string `json:"url"`
	MimeType string `json:"mimeType"`
	Title    string `json:"title"`
	AltText  string `json:"altText"`
}

type HostingWPMediaResult struct {
	apiStatus
	Media  *HostingMedia `json:"media,omitempty"`
	ActsAs string        `json:"actsAs,omitempty"`
}

type HostingManifestArtifact struct {
	Path        string `json:"path"`
	Name        string `json:"name,omitempty"`
	Type        string `json:"type,omitempty"`
	Format      string `json:"format,omitempty"`
	Schema      string `json:"schema,omitempty"`
	Source      string `json:"source,omitempty"`
	Updated     string `json:"updated,omitempty"`
	ID          string `json:"id,omitempty"`
	Description string `json:"description,omitempty"`
	TTL         int    `json:"ttl,omitempty"`
}

type HostingManifestInput struct {
	Artifacts     []HostingManifestArtifact `json:"artifacts"`
	Entity        map[string]any            `json:"entity,omitempty"`
	Policy        map[string]any            `json:"policy,omitempty"`
	Endpoints     []map[string]any          `json:"endpoints,omitempty"`
	Notes         string                    `json:"notes,omitempty"`
	MarkArtifacts bool                      `json:"markArtifacts,omitempty"`
}

type HostingSignWith struct {
	Alg         string `json:"alg"`
	KeyType     string `json:"keyType"`
	Fingerprint string `json:"fingerprint"`
	ValidTo     string `json:"validTo"`
}

type HostingUnmarkedArtifact struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

type HostingManifestResult struct {
	apiStatus
	Domain            string                    `json:"domain,omitempty"`
	AnsName           string                    `json:"ansName,omitempty"`
	ManifestID        string                    `json:"manifestId,omitempty"`
	Manifest          map[string]any            `json:"manifest,omitempty"`
	ManifestPath      string                    `json:"manifestPath,omitempty"`
	SigningInput      string                    `json:"signingInput,omitempty"`
	SignWith          *HostingSignWith          `json:"signWith,omitempty"`
	HowToSign         string                    `json:"howToSign,omitempty"`
	Note              string                    `json:"note,omitempty"`
	MarkedArtifacts   []string                  `json:"markedArtifacts,omitempty"`
	UnmarkedArtifacts []HostingUnmarkedArtifact `json:"unmarkedArtifacts,omitempty"`
}

type HostingPublishManifestArtifact struct {
	Path   string `json:"path"`
	Name   string `json:"name,omitempty"`
	Type   string `json:"type,omitempty"`
	Format string `json:"format,omitempty"`
}

type HostingPublishManifestInput struct {
	Signature  string                           `json:"signature"`
	ManifestID string                           `json:"manifestId,omitempty"`
	Artifacts  []HostingPublishManifestArtifact `json:"artifacts,omitempty"`
	DryRun     bool                             `json:"dryRun,omitempty"`
	Entity     map[string]any                   `json:"entity,omitempty"`
	Policy     map[string]any                   `json:"policy,omitempty"`
	Endpoints  []map[string]any                 `json:"endpoints,omitempty"`
	Notes      string                           `json:"notes,omitempty"`
}

type HostingPublishManifestResult struct {
	apiStatus
	Domain         string           `json:"domain,omitempty"`
	AnsName        string           `json:"ansName,omitempty"`
	ManifestURL    string           `json:"manifestUrl,omitempty"`
	VerifyURL      string           `json:"verifyUrl,omitempty"`
	Collections    []map[string]any `json:"collections,omitempty"`
	Note           string           `json:"note,omitempty"`
	ManifestSHA256 string           `json:"manifestSha256,omitempty"`
}

func (s *HostingService) Plans(ctx context.Context) ([]HostingPlan, error) {
	var r struct {
		apiStatus
		Plans []HostingPlan `json:"plans"`
	}
	if err := s.client.doGet(ctx, "/hosting/plans", nil, &r); err != nil {
		return nil, err
	}
	return r.Plans, nil
}

func (s *HostingService) Get(ctx context.Context, domain string) (*Hosting, error) {
	var r struct {
		apiStatus
		Hosting *Hosting `json:"hosting"`
	}
	if err := s.client.doGet(ctx, "/hosting/get/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return r.Hosting, nil
}

func (s *HostingService) ListBackups(ctx context.Context, domain string, in HostingBackupListInput) (*HostingBackupList, error) {
	var r HostingBackupList
	if err := s.client.do(ctx, "/hosting/backups/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) Create(ctx context.Context, domain string, in HostingCreateInput) (*HostingCreateResult, error) {
	var r HostingCreateResult
	if err := s.client.do(ctx, "/hosting/create/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) Delete(ctx context.Context, domain string, in HostingDeleteInput) ([]string, error) {
	var r apiStatus
	if err := s.client.do(ctx, "/hosting/delete/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return r.Warnings, nil
}

func (s *HostingService) UpdateAutoRenew(ctx context.Context, domain string, autoRenew, dryRun bool) (*HostingAutoRenewResult, error) {
	body := map[string]any{"autoRenew": autoRenew}
	if dryRun {
		body["dryRun"] = true
	}
	var r HostingAutoRenewResult
	if err := s.client.do(ctx, "/hosting/updateAutoRenew/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) CreateBackup(ctx context.Context, domain string, in HostingCreateBackupInput) (*HostingActionResult, error) {
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/createBackup/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) DeleteBackup(ctx context.Context, domain string, in HostingDeleteBackupInput) (*HostingActionResult, error) {
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/deleteBackup/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) RestoreBackup(ctx context.Context, domain string, in HostingRestoreBackupInput) (*HostingRestoreResult, error) {
	var r HostingRestoreResult
	if err := s.client.do(ctx, "/hosting/restoreBackup/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) CreateStaging(ctx context.Context, domain string, in HostingStagingBuildInput) (*HostingStagingResponse, error) {
	var r HostingStagingResponse
	if err := s.client.do(ctx, "/hosting/createStaging/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) GetStaging(ctx context.Context, domain string) (*HostingStagingResponse, error) {
	var r HostingStagingResponse
	if err := s.client.do(ctx, "/hosting/getStaging/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) DeleteStaging(ctx context.Context, domain string, dryRun bool) (*HostingActionResult, error) {
	var body any
	if dryRun {
		body = map[string]any{"dryRun": true}
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/deleteStaging/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) ResetStaging(ctx context.Context, domain string, in HostingStagingBuildInput) (*HostingActionResult, error) {
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/resetStaging/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) PublishStaging(ctx context.Context, domain string, dryRun bool) (*HostingActionResult, error) {
	var body any
	if dryRun {
		body = map[string]any{"dryRun": true}
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/publishStaging/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) SetStagingEnvironment(ctx context.Context, domain, environment string, dryRun bool) (*HostingActionResult, error) {
	body := map[string]any{"type": environment}
	if dryRun {
		body["dryRun"] = true
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/setStagingEnvironment/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) SetStagingGate(ctx context.Context, domain string, in HostingStagingGateInput) (*HostingStagingGateResult, error) {
	var r HostingStagingGateResult
	if err := s.client.do(ctx, "/hosting/setStagingGate/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) SetStagingGuard(ctx context.Context, domain string, in HostingStagingGuardInput) (*HostingActionResult, error) {
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/setStagingGuard/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) SetPHPVersion(ctx context.Context, domain, version string, dryRun bool) (*HostingActionResult, error) {
	body := map[string]any{"version": version}
	if dryRun {
		body["dryRun"] = true
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/setPhpVersion/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) SetWordPressVersion(ctx context.Context, domain, version string, dryRun bool) (*HostingActionResult, error) {
	body := map[string]any{"version": version}
	if dryRun {
		body["dryRun"] = true
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/setWordPressVersion/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) SetSearchVisibility(ctx context.Context, domain string, visible, dryRun bool) (*HostingActionResult, error) {
	body := map[string]any{"visible": visible}
	if dryRun {
		body["dryRun"] = true
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/setSearchVisibility/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) ReissueSSL(ctx context.Context, domain string, dryRun bool) (*HostingActionResult, error) {
	var body any
	if dryRun {
		body = map[string]any{"dryRun": true}
	}
	var r HostingActionResult
	if err := s.client.do(ctx, "/hosting/reissueSsl/"+seg(domain), body, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) ListFiles(ctx context.Context, domain, path string) (*HostingFilesResult, error) {
	var r HostingFilesResult
	if path == "" {
		if err := s.client.doGet(ctx, "/hosting/files/"+seg(domain), nil, &r); err != nil {
			return nil, err
		}
		return &r, nil
	}
	if err := s.client.do(ctx, "/hosting/files/"+seg(domain), map[string]any{"path": path}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) Deploy(ctx context.Context, domain string, files []HostingDeployFile) (*HostingDeployResult, error) {
	var r HostingDeployResult
	if err := s.client.do(ctx, "/hosting/deploy/"+seg(domain), map[string]any{"files": files}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) GetFile(ctx context.Context, domain string, in HostingGetFileInput) ([]HostingFile, error) {
	var r struct {
		apiStatus
		Files []HostingFile `json:"files"`
	}
	if err := s.client.do(ctx, "/hosting/getFile/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return r.Files, nil
}

func (s *HostingService) MakeDir(ctx context.Context, domain, path string) (*HostingDirCreateResult, error) {
	var r HostingDirCreateResult
	if err := s.client.do(ctx, "/hosting/makeDir/"+seg(domain), map[string]any{"path": path}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) DeleteFile(ctx context.Context, domain string, in HostingDeleteFileInput) (*HostingFileDeleteResult, error) {
	var r HostingFileDeleteResult
	if err := s.client.do(ctx, "/hosting/deleteFile/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) CreateWPCredentials(ctx context.Context, domain string, in HostingWPCredentialsCreateInput) (*HostingWPCredentialsResult, error) {
	var r HostingWPCredentialsResult
	if err := s.client.do(ctx, "/hosting/createWpCredentials/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) GetWPCredentials(ctx context.Context, domain, wpUser string) (*HostingWPCredentialList, error) {
	q := url.Values{}
	if wpUser != "" {
		q.Set("wpUser", wpUser)
	}
	var r HostingWPCredentialList
	if err := s.client.doGet(ctx, "/hosting/getWpCredentials/"+seg(domain), q, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) DeleteWPCredentials(ctx context.Context, domain string, in HostingWPCredentialsRevokeInput) (*HostingWPCredentialsRevokeResult, error) {
	var r HostingWPCredentialsRevokeResult
	if err := s.client.do(ctx, "/hosting/deleteWpCredentials/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) WPRequest(ctx context.Context, domain string, in HostingWPRequestInput) (*HostingWPResponse, error) {
	var r HostingWPResponse
	if err := s.client.do(ctx, "/hosting/wpRequest/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) WPUploadMedia(ctx context.Context, domain string, in HostingWPMediaInput) (*HostingWPMediaResult, error) {
	var r HostingWPMediaResult
	if err := s.client.do(ctx, "/hosting/wpUploadMedia/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) Manifest(ctx context.Context, domain string, in HostingManifestInput) (*HostingManifestResult, error) {
	var r HostingManifestResult
	if err := s.client.do(ctx, "/hosting/manifest/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *HostingService) PublishManifest(ctx context.Context, domain string, in HostingPublishManifestInput) (*HostingPublishManifestResult, error) {
	var r HostingPublishManifestResult
	if err := s.client.do(ctx, "/hosting/publishManifest/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
