package porkbun

type CloudflareService struct {
	client *Client
}

func newCloudflareService(c *Client) *CloudflareService {
	return &CloudflareService{client: c}
}
