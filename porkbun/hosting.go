package porkbun

type HostingService struct {
	client *Client
}

func newHostingService(c *Client) *HostingService {
	return &HostingService{client: c}
}
