package porkbun

type CloseoutService struct {
	client *Client
}

func newCloseoutService(c *Client) *CloseoutService {
	return &CloseoutService{client: c}
}
