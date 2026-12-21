package porkbun

type SandboxService struct {
	client *Client
}

func newSandboxService(c *Client) *SandboxService {
	return &SandboxService{client: c}
}
