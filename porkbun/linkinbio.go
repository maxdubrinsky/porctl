package porkbun

import (
	"context"
	"encoding/json"
)

type LinkInBioService struct {
	client *Client
}

func newLinkInBioService(c *Client) *LinkInBioService {
	return &LinkInBioService{client: c}
}

type LinkInBioOpt[T any] struct {
	Set   bool
	Value *T
}

func (o LinkInBioOpt[T]) IsZero() bool { return !o.Set }

func (o LinkInBioOpt[T]) MarshalJSON() ([]byte, error) {
	if o.Value == nil {
		return []byte("null"), nil
	}
	return json.Marshal(*o.Value)
}

func (o *LinkInBioOpt[T]) SetValue(v T) {
	o.Set = true
	o.Value = &v
}

func (o *LinkInBioOpt[T]) SetNull() {
	o.Set = true
	o.Value = nil
}

type LinkInBioPlan struct {
	SKU      string  `json:"sku"`
	Name     string  `json:"name"`
	Free     bool    `json:"free"`
	Price    int     `json:"price"`
	Interval *string `json:"interval"`
}

type LinkInBioFeatures struct {
	MaxLinks           int  `json:"maxLinks"`
	Scheduling         bool `json:"scheduling"`
	Animation          bool `json:"animation"`
	PasscodeProtection bool `json:"passcodeProtection"`
	AnalyticsIDs       bool `json:"analyticsIds"`
	UTMParameters      bool `json:"utmParameters"`
	MailingList        bool `json:"mailingList"`
}

type LinkInBioProfile struct {
	Title     *string `json:"title"`
	Bio       *string `json:"bio"`
	AvatarURL *string `json:"avatarUrl"`
}

type LinkInBioProtection struct {
	Type        string  `json:"type"`
	Value       *string `json:"value,omitempty"`
	Explanation *string `json:"explanation,omitempty"`
}

type LinkInBioLink struct {
	ID         int                  `json:"id"`
	Type       string               `json:"type"`
	Title      string               `json:"title"`
	URL        *string              `json:"url"`
	Enabled    bool                 `json:"enabled"`
	Position   int                  `json:"position"`
	StartDate  *string              `json:"startDate"`
	EndDate    *string              `json:"endDate"`
	Animation  *string              `json:"animation"`
	Protection *LinkInBioProtection `json:"protection"`
	ImageURL   *string              `json:"imageUrl"`
}

type LinkInBioSocials struct {
	Location  string  `json:"location"`
	Email     *string `json:"email"`
	Instagram *string `json:"instagram"`
	Facebook  *string `json:"facebook"`
	TikTok    *string `json:"tiktok"`
	YouTube   *string `json:"youtube"`
	Twitter   *string `json:"twitter"`
	LinkedIn  *string `json:"linkedin"`
}

type LinkInBioAppearance struct {
	Preset               *string `json:"preset"`
	FontFamily           *string `json:"fontFamily"`
	ButtonStyle          *string `json:"buttonStyle"`
	Radius               *int    `json:"radius"`
	PageBackgroundMode   *string `json:"pageBackgroundMode"`
	TextAlign            *string `json:"textAlign"`
	PageBackgroundColor  *string `json:"pageBackgroundColor"`
	PageBackgroundColor2 *string `json:"pageBackgroundColor2"`
	PageColor            *string `json:"pageColor"`
	BoxBackgroundColor   *string `json:"boxBackgroundColor"`
	BorderColor          *string `json:"borderColor"`
}

type LinkInBioAnalytics struct {
	GoogleAnalyticsID *string `json:"googleAnalyticsId"`
	FacebookPixelID   *string `json:"facebookPixelId"`
	TwitterPixelID    *string `json:"twitterPixelId"`
	TikTokPixelID     *string `json:"tikTokPixelId"`
	UTMSource         *string `json:"utmSource"`
	UTMMedium         *string `json:"utmMedium"`
}

type LinkInBioMailingList struct {
	Enabled  bool    `json:"enabled"`
	Provider *string `json:"provider"`
}

type LinkInBioSettings struct {
	SensitiveContent *string              `json:"sensitiveContent"`
	Analytics        LinkInBioAnalytics   `json:"analytics"`
	MailingList      LinkInBioMailingList `json:"mailingList"`
}

type LinkInBio struct {
	Domain     string              `json:"domain"`
	URL        string              `json:"url"`
	Delivery   string              `json:"delivery"`
	Plan       LinkInBioPlan       `json:"plan"`
	Status     string              `json:"status"`
	IsTrial    bool                `json:"isTrial"`
	ExpireDate *string             `json:"expireDate"`
	Features   LinkInBioFeatures   `json:"features"`
	LinkCount  int                 `json:"linkCount"`
	Profile    LinkInBioProfile    `json:"profile"`
	Links      []LinkInBioLink     `json:"links"`
	Socials    LinkInBioSocials    `json:"socials"`
	Appearance LinkInBioAppearance `json:"appearance"`
	Settings   LinkInBioSettings   `json:"settings"`
	EditorURL  string              `json:"editorUrl"`
}

type LinkInBioLinkResult struct {
	Link      LinkInBioLink `json:"link"`
	LinkInBio LinkInBio     `json:"linkInBio"`
}

type LinkInBioCreateInput struct {
	AgreeToNameserverChange bool `json:"agreeToNameserverChange,omitempty"`
	DryRun                  bool `json:"dryRun,omitempty"`
}

type LinkInBioProfileInput struct {
	Title  *string              `json:"title,omitempty"`
	Bio    *string              `json:"bio,omitempty"`
	Avatar LinkInBioOpt[string] `json:"avatar,omitzero"`
	DryRun bool                 `json:"dryRun,omitempty"`
}

type LinkInBioLinkInput struct {
	Type       string                            `json:"type,omitempty"`
	Title      string                            `json:"title"`
	URL        string                            `json:"url,omitempty"`
	Enabled    *bool                             `json:"enabled,omitempty"`
	StartDate  LinkInBioOpt[string]              `json:"startDate,omitzero"`
	EndDate    LinkInBioOpt[string]              `json:"endDate,omitzero"`
	Animation  LinkInBioOpt[string]              `json:"animation,omitzero"`
	Protection LinkInBioOpt[LinkInBioProtection] `json:"protection,omitzero"`
	Position   string                            `json:"position,omitempty"`
	DryRun     bool                              `json:"dryRun,omitempty"`
}

type LinkInBioEditLinkInput struct {
	ID         int                               `json:"id"`
	Type       *string                           `json:"type,omitempty"`
	Title      *string                           `json:"title,omitempty"`
	URL        *string                           `json:"url,omitempty"`
	Enabled    *bool                             `json:"enabled,omitempty"`
	StartDate  LinkInBioOpt[string]              `json:"startDate,omitzero"`
	EndDate    LinkInBioOpt[string]              `json:"endDate,omitzero"`
	Animation  LinkInBioOpt[string]              `json:"animation,omitzero"`
	Protection LinkInBioOpt[LinkInBioProtection] `json:"protection,omitzero"`
	DryRun     bool                              `json:"dryRun,omitempty"`
}

type LinkInBioDeleteLinkInput struct {
	ID     int  `json:"id"`
	DryRun bool `json:"dryRun,omitempty"`
}

type LinkInBioReorderInput struct {
	IDs    []int `json:"ids"`
	DryRun bool  `json:"dryRun,omitempty"`
}

type LinkInBioSocialsInput struct {
	Location string             `json:"location,omitempty"`
	Socials  map[string]*string `json:"socials,omitempty"`
	DryRun   bool               `json:"dryRun,omitempty"`
}

type LinkInBioAppearanceInput struct {
	Preset               LinkInBioOpt[string] `json:"preset,omitzero"`
	FontFamily           LinkInBioOpt[string] `json:"fontFamily,omitzero"`
	ButtonStyle          LinkInBioOpt[string] `json:"buttonStyle,omitzero"`
	Radius               LinkInBioOpt[int]    `json:"radius,omitzero"`
	PageBackgroundMode   LinkInBioOpt[string] `json:"pageBackgroundMode,omitzero"`
	TextAlign            LinkInBioOpt[string] `json:"textAlign,omitzero"`
	PageBackgroundColor  LinkInBioOpt[string] `json:"pageBackgroundColor,omitzero"`
	PageBackgroundColor2 LinkInBioOpt[string] `json:"pageBackgroundColor2,omitzero"`
	PageColor            LinkInBioOpt[string] `json:"pageColor,omitzero"`
	BoxBackgroundColor   LinkInBioOpt[string] `json:"boxBackgroundColor,omitzero"`
	BorderColor          LinkInBioOpt[string] `json:"borderColor,omitzero"`
	DryRun               bool                 `json:"dryRun,omitempty"`
}

type LinkInBioSettingsInput struct {
	SensitiveContent LinkInBioOpt[string] `json:"sensitiveContent,omitzero"`
	Analytics        map[string]string    `json:"analytics,omitempty"`
	DryRun           bool                 `json:"dryRun,omitempty"`
}

type linkInBioResponse struct {
	apiStatus
	LinkInBio LinkInBio `json:"linkInBio"`
}

type linkInBioLinkResponse struct {
	apiStatus
	Link      LinkInBioLink `json:"link"`
	LinkInBio LinkInBio     `json:"linkInBio"`
}

func (s *LinkInBioService) Get(ctx context.Context, domain string) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/get/"+seg(domain), nil, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) Create(ctx context.Context, domain string, in LinkInBioCreateInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/create/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) UpdateProfile(ctx context.Context, domain string, in LinkInBioProfileInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/updateProfile/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) AddLink(ctx context.Context, domain string, in LinkInBioLinkInput) (*LinkInBioLinkResult, error) {
	var r linkInBioLinkResponse
	if err := s.client.do(ctx, "/linkinbio/addLink/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &LinkInBioLinkResult{Link: r.Link, LinkInBio: r.LinkInBio}, nil
}

func (s *LinkInBioService) EditLink(ctx context.Context, domain string, in LinkInBioEditLinkInput) (*LinkInBioLinkResult, error) {
	var r linkInBioLinkResponse
	if err := s.client.do(ctx, "/linkinbio/editLink/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &LinkInBioLinkResult{Link: r.Link, LinkInBio: r.LinkInBio}, nil
}

func (s *LinkInBioService) DeleteLink(ctx context.Context, domain string, in LinkInBioDeleteLinkInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/deleteLink/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) ReorderLinks(ctx context.Context, domain string, in LinkInBioReorderInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/reorderLinks/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) UpdateSocials(ctx context.Context, domain string, in LinkInBioSocialsInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/updateSocials/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) UpdateAppearance(ctx context.Context, domain string, in LinkInBioAppearanceInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/updateAppearance/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}

func (s *LinkInBioService) UpdateSettings(ctx context.Context, domain string, in LinkInBioSettingsInput) (*LinkInBio, error) {
	var r linkInBioResponse
	if err := s.client.do(ctx, "/linkinbio/updateSettings/"+seg(domain), in, &r); err != nil {
		return nil, err
	}
	return &r.LinkInBio, nil
}
