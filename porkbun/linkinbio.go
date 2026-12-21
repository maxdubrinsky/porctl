package porkbun

type LinkInBioService struct {
	client *Client
}

func newLinkInBioService(c *Client) *LinkInBioService {
	return &LinkInBioService{client: c}
}
