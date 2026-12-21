package porkbun

type EmailService struct {
	client *Client
}

func newEmailService(c *Client) *EmailService {
	return &EmailService{client: c}
}
