package porkbun

type ANSService struct {
	client *Client
}

func newANSService(c *Client) *ANSService {
	return &ANSService{client: c}
}
