package porkbun

type AftermarketService struct {
	client *Client
}

func newAftermarketService(c *Client) *AftermarketService {
	return &AftermarketService{client: c}
}
