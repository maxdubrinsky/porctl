package porkbun

type APIKeyService struct {
	client *Client
}

func newAPIKeyService(c *Client) *APIKeyService {
	return &APIKeyService{client: c}
}
