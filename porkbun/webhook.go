package porkbun

import (
	"context"
	"net/url"
	"strconv"
)

type WebhookService struct {
	client *Client
}

func newWebhookService(c *Client) *WebhookService {
	return &WebhookService{client: c}
}

type WebhookEndpoint struct {
	ID                  int      `json:"id"`
	URL                 string   `json:"url"`
	Secret              string   `json:"secret,omitempty"`
	Events              []string `json:"events"`
	Status              string   `json:"status"`
	ConsecutiveFailures int      `json:"consecutiveFailures"`
	LastSuccessDate     string   `json:"lastSuccessDate,omitempty"`
	LastFailureDate     string   `json:"lastFailureDate,omitempty"`
	LastError           string   `json:"lastError,omitempty"`
	CreateDate          string   `json:"createDate,omitempty"`
}

type WebhookDelivery struct {
	ID            int            `json:"id"`
	EndpointID    int            `json:"endpointId"`
	EventType     string         `json:"eventType"`
	EventID       string         `json:"eventId"`
	Status        string         `json:"status"`
	Attempts      int            `json:"attempts"`
	MaxAttempts   int            `json:"maxAttempts"`
	HTTPStatus    int            `json:"httpStatus,omitempty"`
	LastError     string         `json:"lastError,omitempty"`
	NextAttemptAt string         `json:"nextAttemptAt,omitempty"`
	CreateDate    string         `json:"createDate,omitempty"`
	DeliveredDate string         `json:"deliveredDate,omitempty"`
	Payload       map[string]any `json:"payload,omitempty"`
}

type WebhookDeliveries struct {
	apiStatus
	Deliveries []WebhookDelivery `json:"deliveries"`
	Total      int               `json:"total"`
	Start      int               `json:"start"`
	Limit      int               `json:"limit"`
}

type WebhookCreateInput struct {
	URL    string
	Events []string
}

type WebhookUpdateInput struct {
	URL    string
	Events []string
	Status string
}

type WebhookDeliveriesInput struct {
	EndpointID int
	Status     string
	Start      int
	Limit      int
}

type WebhookResendResult struct {
	apiStatus
	Delivery *WebhookDelivery `json:"delivery,omitempty"`
}

type WebhookTestResult struct {
	apiStatus
	EventID string `json:"eventId,omitempty"`
}

type webhookEndpointResponse struct {
	apiStatus
	Endpoint WebhookEndpoint `json:"endpoint"`
}

func (s *WebhookService) Create(ctx context.Context, in WebhookCreateInput) (*WebhookEndpoint, error) {
	body := map[string]any{"url": in.URL}
	if len(in.Events) > 0 {
		body["events"] = in.Events
	}
	var r webhookEndpointResponse
	if err := s.client.do(ctx, "/webhook/create", body, &r); err != nil {
		return nil, err
	}
	return &r.Endpoint, nil
}

func (s *WebhookService) List(ctx context.Context) ([]WebhookEndpoint, error) {
	var r struct {
		apiStatus
		Endpoints []WebhookEndpoint `json:"endpoints"`
	}
	if err := s.client.doGet(ctx, "/webhook/list", nil, &r); err != nil {
		return nil, err
	}
	return r.Endpoints, nil
}

func (s *WebhookService) Get(ctx context.Context, id int) (*WebhookEndpoint, error) {
	var r webhookEndpointResponse
	if err := s.client.doGet(ctx, "/webhook/get/"+seg(strconv.Itoa(id)), nil, &r); err != nil {
		return nil, err
	}
	return &r.Endpoint, nil
}

func (s *WebhookService) Update(ctx context.Context, id int, in WebhookUpdateInput) (*WebhookEndpoint, error) {
	body := map[string]any{"id": id}
	if in.URL != "" {
		body["url"] = in.URL
	}
	if in.Events != nil {
		body["events"] = in.Events
	}
	if in.Status != "" {
		body["status"] = in.Status
	}
	var r webhookEndpointResponse
	if err := s.client.do(ctx, "/webhook/update", body, &r); err != nil {
		return nil, err
	}
	return &r.Endpoint, nil
}

func (s *WebhookService) Delete(ctx context.Context, id int) error {
	return s.client.do(ctx, "/webhook/delete", map[string]any{"id": id}, nil)
}

func (s *WebhookService) RotateSecret(ctx context.Context, id int) (*WebhookEndpoint, error) {
	var r webhookEndpointResponse
	if err := s.client.do(ctx, "/webhook/rotateSecret", map[string]any{"id": id}, &r); err != nil {
		return nil, err
	}
	return &r.Endpoint, nil
}

func (s *WebhookService) Test(ctx context.Context, id int) (*WebhookTestResult, error) {
	var r WebhookTestResult
	if err := s.client.do(ctx, "/webhook/test", map[string]any{"id": id}, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *WebhookService) Resend(ctx context.Context, id int) (*WebhookResendResult, error) {
	var r struct {
		apiStatus
		Delivery WebhookDelivery `json:"delivery"`
	}
	if err := s.client.do(ctx, "/webhook/resend", map[string]any{"id": id}, &r); err != nil {
		return nil, err
	}
	return &WebhookResendResult{apiStatus: r.apiStatus, Delivery: &r.Delivery}, nil
}

func (s *WebhookService) Deliveries(ctx context.Context, in WebhookDeliveriesInput) (*WebhookDeliveries, error) {
	q := url.Values{}
	if in.EndpointID > 0 {
		q.Set("endpointId", strconv.Itoa(in.EndpointID))
	}
	if in.Status != "" {
		q.Set("status", in.Status)
	}
	if in.Start > 0 {
		q.Set("start", strconv.Itoa(in.Start))
	}
	if in.Limit > 0 {
		q.Set("limit", strconv.Itoa(in.Limit))
	}
	var r WebhookDeliveries
	if err := s.client.doGet(ctx, "/webhook/deliveries", q, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *WebhookService) Delivery(ctx context.Context, id int) (*WebhookDelivery, error) {
	var r struct {
		apiStatus
		Delivery WebhookDelivery `json:"delivery"`
	}
	if err := s.client.doGet(ctx, "/webhook/delivery/"+seg(strconv.Itoa(id)), nil, &r); err != nil {
		return nil, err
	}
	return &r.Delivery, nil
}

func (s *WebhookService) EventTypes(ctx context.Context) ([]string, error) {
	var r struct {
		apiStatus
		EventTypes []string `json:"eventTypes"`
	}
	if err := s.client.doGet(ctx, "/webhook/eventTypes", nil, &r); err != nil {
		return nil, err
	}
	return r.EventTypes, nil
}
