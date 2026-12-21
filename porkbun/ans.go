package porkbun

import (
	"context"
	"net/url"
)

type ANSService struct {
	client *Client
}

func newANSService(c *Client) *ANSService {
	return &ANSService{client: c}
}

type ANSAgent struct {
	AgentID     string `json:"agentId"`
	AnsName     string `json:"ansName"`
	Host        string `json:"host"`
	Version     string `json:"version"`
	Status      string `json:"status"`
	CertExpires string `json:"certExpires,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

type ANSDNSResult struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Value     string `json:"value"`
	Published bool   `json:"published"`
	Message   string `json:"message,omitempty"`
}

type ANSProofs struct {
	Identity   string `json:"identity"`
	Liveness   string `json:"liveness"`
	Possession string `json:"possession"`
}

type ANSLog struct {
	Host     string `json:"host"`
	Registry string `json:"registry"`
}

type ANSCheck struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Result   string `json:"result"`
	Severity string `json:"severity,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

type ANSCheckResult struct {
	Verdict     string     `json:"verdict"`
	Proofs      ANSProofs  `json:"proofs"`
	Log         *ANSLog    `json:"log"`
	Checks      []ANSCheck `json:"checks"`
	Warnings    []string   `json:"warnings,omitempty"`
	DNSSECOffer string     `json:"dnssecOffer,omitempty"`
}

type ANSIdentityCertificate struct {
	Fingerprint    string `json:"fingerprint"`
	CertificatePEM string `json:"certificatePEM,omitempty"`
	ChainPEM       string `json:"chainPEM,omitempty"`
	X5C            string `json:"x5c,omitempty"`
	KeyType        string `json:"keyType,omitempty"`
	SignsWith      string `json:"signsWith,omitempty"`
	ValidFrom      string `json:"validFrom,omitempty"`
	ValidTo        string `json:"validTo,omitempty"`
	SerialNumber   string `json:"serialNumber,omitempty"`
	Issuer         string `json:"issuer,omitempty"`
	Newest         bool   `json:"newest,omitempty"`
}

type ANSCertificatesResult struct {
	AgentID              string                   `json:"agentId"`
	AnsName              string                   `json:"ansName"`
	IdentityRootURL      string                   `json:"identityRootUrl"`
	IdentityCertificates []ANSIdentityCertificate `json:"identityCertificates"`
	Note                 string                   `json:"note,omitempty"`
}

type ANSAdvanceResult struct {
	AgentStatus string         `json:"agentStatus"`
	DNSResults  []ANSDNSResult `json:"dnsResults,omitempty"`
	Warnings    []string       `json:"warnings,omitempty"`
}

type ANSEnableDNSSECResult struct {
	Domain   string   `json:"domain"`
	Message  string   `json:"message"`
	Warnings []string `json:"warnings,omitempty"`
}

type ANSRegisterInput struct {
	EndpointURL          string `json:"endpointUrl"`
	IdentityCSRPEM       string `json:"identityCsrPEM"`
	Version              string `json:"version,omitempty"`
	Protocol             string `json:"protocol,omitempty"`
	DisplayName          string `json:"displayName,omitempty"`
	Description          string `json:"description,omitempty"`
	Capabilities         any    `json:"capabilities,omitempty"`
	MetaDataURL          string `json:"metaDataUrl,omitempty"`
	Transports           any    `json:"transports,omitempty"`
	AgentHost            string `json:"agentHost,omitempty"`
	ServerCertificatePEM string `json:"serverCertificatePEM,omitempty"`
	DryRun               bool   `json:"dryRun,omitempty"`
}

type ANSRegisterResult struct {
	AgentStatus string         `json:"agentStatus"`
	AgentID     string         `json:"agentId"`
	AnsName     string         `json:"ansName"`
	DNSResults  []ANSDNSResult `json:"dnsResults,omitempty"`
	Warnings    []string       `json:"warnings,omitempty"`
}

type ANSRevokeInput struct {
	Reason   string `json:"reason,omitempty"`
	Comments string `json:"comments,omitempty"`
	DryRun   bool   `json:"dryRun,omitempty"`
	Confirm  string `json:"confirm"`
}

type ANSRevokeResult struct {
	AgentStatus      string   `json:"agentStatus"`
	ManualDNSCleanup []string `json:"manualDnsCleanup,omitempty"`
	AlreadyRevoked   bool     `json:"alreadyRevoked"`
	Warnings         []string `json:"warnings,omitempty"`
}

type ANSRotateIdentityInput struct {
	IdentityCSRPEM string `json:"identityCsrPEM"`
	DryRun         bool   `json:"dryRun,omitempty"`
}

type ANSRotateIdentityResult struct {
	AgentID              string                   `json:"agentId"`
	AnsName              string                   `json:"ansName"`
	CSRStatus            string                   `json:"csrStatus"`
	IdentityCertificates []ANSIdentityCertificate `json:"identityCertificates"`
	Note                 string                   `json:"note,omitempty"`
	Warnings             []string                 `json:"warnings,omitempty"`
}

type ANSSearchInput struct {
	Query        string   `json:"query"`
	Tags         []string `json:"tags,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
	PageSize     int      `json:"pageSize,omitempty"`
	PageToken    string   `json:"pageToken,omitempty"`
}

type ANSSearchResultItem struct {
	AnsName      string   `json:"ansName"`
	DisplayName  string   `json:"displayName"`
	Description  string   `json:"description"`
	Version      string   `json:"version"`
	Type         string   `json:"type"`
	AgentURL     string   `json:"agentUrl"`
	Capabilities []any    `json:"capabilities"`
	Tags         []string `json:"tags"`
	UpdatedAt    string   `json:"updatedAt"`
	Score        FlexInt  `json:"score"`
}

type ANSSearchResult struct {
	Results   []ANSSearchResultItem `json:"results"`
	PageToken *string               `json:"pageToken"`
}

type ANSEndpoint struct {
	Profile     string `json:"profile"`
	Protocol    string `json:"protocol,omitempty"`
	URL         string `json:"url,omitempty"`
	Port        *int   `json:"port,omitempty"`
	MetadataURL string `json:"metadataUrl,omitempty"`
}

type ANSIdentityCert struct {
	Fingerprint string `json:"fingerprint"`
	NotAfter    string `json:"notAfter,omitempty"`
	Type        string `json:"type,omitempty"`
}

type ANSVerifyHostResult struct {
	Host          string            `json:"host"`
	Verdict       string            `json:"verdict"`
	Proofs        ANSProofs         `json:"proofs"`
	Log           *ANSLog           `json:"log"`
	AnsName       string            `json:"ansName,omitempty"`
	AgentID       string            `json:"agentId,omitempty"`
	AgentStatus   string            `json:"agentStatus,omitempty"`
	AgentURL      string            `json:"agentUrl,omitempty"`
	Endpoints     []ANSEndpoint     `json:"endpoints,omitempty"`
	ExpiresAt     string            `json:"expiresAt,omitempty"`
	IdentityCerts []ANSIdentityCert `json:"identityCerts,omitempty"`
	Checks        []ANSCheck        `json:"checks"`
	Warnings      []string          `json:"warnings,omitempty"`
	CheckedAt     string            `json:"checkedAt"`
	PublicData    bool              `json:"publicData"`
	Cached        bool              `json:"cached"`
}

type ANSVerifyArtifactResult struct {
	URL              string   `json:"url"`
	Provenance       string   `json:"provenance"`
	DiscoveredVia    string   `json:"discoveredVia,omitempty"`
	ManifestURL      string   `json:"manifestUrl,omitempty"`
	SHA256           string   `json:"sha256,omitempty"`
	ExpectedSHA256   string   `json:"expectedSha256,omitempty"`
	SignedBy         any      `json:"signedBy"`
	ManifestSignedBy any      `json:"manifestSignedBy"`
	IdenticalTo      string   `json:"identicalTo,omitempty"`
	Superseded       bool     `json:"superseded"`
	PendingPublish   bool     `json:"pendingPublish"`
	Agent            any      `json:"agent"`
	Manifest         any      `json:"manifest"`
	Warnings         []string `json:"warnings,omitempty"`
	CheckedAt        string   `json:"checkedAt"`
	PublicData       bool     `json:"publicData"`
	Cached           bool     `json:"cached"`
}

type ANSVerifyManifestInput struct {
	URL            string
	CheckArtifacts *bool
	Fresh          bool
}

type ANSManifestSigner struct {
	AnsName     string `json:"ansName"`
	Fingerprint string `json:"fingerprint"`
}

type ANSManifestAgent struct {
	Host    string `json:"host"`
	AnsName string `json:"ansName"`
	AgentID string `json:"agentId"`
}

type ANSArtifactCheck struct {
	Name     string `json:"name,omitempty"`
	Href     string `json:"href"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual"`
	Result   string `json:"result"`
	Detail   string `json:"detail,omitempty"`
}

type ANSVerifyManifestResult struct {
	Authentic      bool               `json:"authentic"`
	Inconclusive   bool               `json:"inconclusive"`
	ManifestSHA256 string             `json:"manifestSha256,omitempty"`
	ManifestBytes  *int               `json:"manifestBytes"`
	ArtifactsOK    *bool              `json:"artifactsOk"`
	PendingPublish bool               `json:"pendingPublish"`
	Superseded     bool               `json:"superseded"`
	SignedBy       *ANSManifestSigner `json:"signedBy,omitempty"`
	Agent          *ANSManifestAgent  `json:"agent,omitempty"`
	AgentLive      *bool              `json:"agentLive"`
	AgentStatus    string             `json:"agentStatus,omitempty"`
	AgentVerdict   string             `json:"agentVerdict,omitempty"`
	Checks         []ANSCheck         `json:"checks,omitempty"`
	Artifacts      []ANSArtifactCheck `json:"artifacts,omitempty"`
	Warnings       []string           `json:"warnings,omitempty"`
	CheckedAt      string             `json:"checkedAt"`
	PublicData     bool               `json:"publicData"`
	Cached         bool               `json:"cached"`
}

func ansPathQuery(path string, values url.Values) string {
	if enc := values.Encode(); enc != "" {
		return path + "?" + enc
	}
	return path
}

func (s *ANSService) ListAll(ctx context.Context) ([]ANSAgent, error) {
	var r struct {
		apiStatus
		Agents []ANSAgent `json:"agents"`
	}
	if err := s.client.do(ctx, "/ans/listAll", nil, &r); err != nil {
		return nil, err
	}
	return r.Agents, nil
}

func (s *ANSService) Get(ctx context.Context, agentID string) (*ANSAgent, error) {
	var r struct {
		apiStatus
		Agent *ANSAgent `json:"agent"`
	}
	if err := s.client.do(ctx, "/ans/get/"+seg(agentID), nil, &r); err != nil {
		return nil, err
	}
	if r.Agent == nil {
		r.Agent = &ANSAgent{}
	}
	return r.Agent, nil
}

func (s *ANSService) Check(ctx context.Context, agentID string) (*ANSCheckResult, error) {
	var res ANSCheckResult
	if err := s.client.do(ctx, "/ans/check/"+seg(agentID), nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *ANSService) Certificates(ctx context.Context, agentID string) (*ANSCertificatesResult, error) {
	var r ANSCertificatesResult
	if err := s.client.do(ctx, "/ans/certificates/"+seg(agentID), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *ANSService) Search(ctx context.Context, in ANSSearchInput) (*ANSSearchResult, error) {
	var r ANSSearchResult
	if err := s.client.do(ctx, "/ans/search", in, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *ANSService) Register(ctx context.Context, in ANSRegisterInput) (*ANSRegisterResult, error) {
	var res ANSRegisterResult
	if err := s.client.do(ctx, "/ans/register", in, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *ANSService) Advance(ctx context.Context, agentID string, dryRun bool) (*ANSAdvanceResult, error) {
	var body any
	if dryRun {
		body = map[string]any{"dryRun": true}
	}
	var res ANSAdvanceResult
	if err := s.client.do(ctx, "/ans/advance/"+seg(agentID), body, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *ANSService) EnableDNSSEC(ctx context.Context, agentID string, dryRun bool) (*ANSEnableDNSSECResult, error) {
	var body any
	if dryRun {
		body = map[string]any{"dryRun": true}
	}
	var res ANSEnableDNSSECResult
	if err := s.client.do(ctx, "/ans/enableDnssec/"+seg(agentID), body, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *ANSService) Revoke(ctx context.Context, agentID string, in ANSRevokeInput) (*ANSRevokeResult, error) {
	var res ANSRevokeResult
	if err := s.client.do(ctx, "/ans/revoke/"+seg(agentID), in, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *ANSService) RotateIdentity(ctx context.Context, agentID string, in ANSRotateIdentityInput) (*ANSRotateIdentityResult, error) {
	var res ANSRotateIdentityResult
	if err := s.client.do(ctx, "/ans/rotateIdentity/"+seg(agentID), in, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *ANSService) VerifyHost(ctx context.Context, host, version string) (*ANSVerifyHostResult, error) {
	q := url.Values{}
	if version != "" {
		q.Set("version", version)
	}
	var r ANSVerifyHostResult
	if err := s.client.do(ctx, ansPathQuery("/ans/verifyHost/"+seg(host), q), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *ANSService) VerifyArtifact(ctx context.Context, rawURL string, fresh bool) (*ANSVerifyArtifactResult, error) {
	q := url.Values{}
	q.Set("url", rawURL)
	if fresh {
		q.Set("fresh", "1")
	}
	var r ANSVerifyArtifactResult
	if err := s.client.do(ctx, ansPathQuery("/ans/verifyArtifact", q), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *ANSService) VerifyManifest(ctx context.Context, in ANSVerifyManifestInput) (*ANSVerifyManifestResult, error) {
	q := url.Values{}
	q.Set("url", in.URL)
	if in.CheckArtifacts != nil && !*in.CheckArtifacts {
		q.Set("checkArtifacts", "0")
	}
	if in.Fresh {
		q.Set("fresh", "1")
	}
	var r ANSVerifyManifestResult
	if err := s.client.do(ctx, ansPathQuery("/ans/verifyManifest", q), nil, &r); err != nil {
		return nil, err
	}
	return &r, nil
}
