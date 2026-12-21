package porkbun

type WebhookService struct {
	client *Client
}

func newWebhookService(c *Client) *WebhookService {
	return &WebhookService{client: c}
}
