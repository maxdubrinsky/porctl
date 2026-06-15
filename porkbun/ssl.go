package porkbun

import "context"

// SSLService retrieves issued SSL certificate bundles.
type SSLService struct {
	client *Client
}

// SSLBundle is the Let's Encrypt certificate bundle for a domain. The
// certificate must already be issued (the API reports HAVECERT) or retrieval
// fails. CertificateChain contains the leaf certificate followed by any
// intermediates, in PEM form.
type SSLBundle struct {
	CertificateChain string `json:"certificatechain"`
	PrivateKey       string `json:"privatekey"`
	PublicKey        string `json:"publickey"`
}

// Retrieve downloads the SSL certificate bundle for the domain.
func (s *SSLService) Retrieve(ctx context.Context, domain string) (*SSLBundle, error) {
	var b SSLBundle
	if err := s.client.do(ctx, "/ssl/retrieve/"+seg(domain), nil, &b); err != nil {
		return nil, err
	}
	return &b, nil
}
