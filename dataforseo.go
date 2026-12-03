// Package dataforseo is a DataForSEO v3 API client for Laravel for Go: SERP,
// keyword data, backlinks, on-page and DataForSEO Labs. Every task endpoint
// posts the JSON array of tasks DataForSEO expects.
package dataforseo

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Object is a JSON object.
type Object = map[string]any

// Config holds the package settings, read from DATAFORSEO_* env vars.
type Config struct {
	Login    string // DATAFORSEO_LOGIN (HTTP basic auth)
	Password string // DATAFORSEO_PASSWORD
	BaseURL  string // DATAFORSEO_BASE_URL, default https://api.dataforseo.com/v3
}

// Locale is where and in which language to search.
type Locale struct {
	LocationCode int
	LanguageCode string
}

// DefaultLocale is the United States (2840), English.
var DefaultLocale = Locale{LocationCode: 2840, LanguageCode: "en"}

// APIError is a non-2xx answer, with DataForSEO's status_message.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("dataforseo API error (%d): %s", e.Status, e.Message)
}

// DataForSEO is the package and the client.
type DataForSEO struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. Configure functions run after the env is read.
func New(configure ...func(cfg *Config)) *DataForSEO {
	return &DataForSEO{configure: configure}
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *DataForSEO {
	return &DataForSEO{config: cfg}
}

// Register reads DATAFORSEO_* and installs the client.
func (d *DataForSEO) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{
		Login:    env.String("DATAFORSEO_LOGIN", ""),
		Password: env.String("DATAFORSEO_PASSWORD", ""),
		BaseURL:  env.String("DATAFORSEO_BASE_URL", ""),
	}
	for _, configure := range d.configure {
		configure(&cfg)
	}
	d.config = cfg
	app.Services(d)
	return nil
}

// From returns the DataForSEO installed on ctx's application.
func From(ctx context.Context) *DataForSEO {
	return laravel.ServicesOf[*DataForSEO](ctx)
}

func (d *DataForSEO) call(ctx context.Context, method, uri string, body any) (any, error) {
	base := d.config.BaseURL
	if base == "" {
		base = "https://api.dataforseo.com/v3"
	}
	client := httpclient.BaseURL(strings.TrimRight(base, "/")).
		BasicAuth(d.config.Login, d.config.Password).
		AcceptJSON()
	if body != nil {
		client = client.JSON(body)
	}
	res, err := client.Send(ctx, method, uri)
	if err != nil {
		return nil, err
	}
	var decoded any
	_ = json.Unmarshal(res.Body, &decoded)
	if res.Failed() {
		message := strings.TrimSpace(string(res.Body))
		if object, ok := decoded.(Object); ok {
			if text, ok := object["status_message"].(string); ok {
				message = text
			} else if text, ok := object["message"].(string); ok {
				message = text
			}
		}
		return nil, &APIError{Status: res.Status, Message: message}
	}
	if decoded == nil {
		decoded = Object{}
	}
	return decoded, nil
}

// Post sends a task array.
func (d *DataForSEO) Post(ctx context.Context, uri string, tasks any) (any, error) {
	return d.call(ctx, "POST", uri, tasks)
}

// Get sends a GET; the result is the decoded JSON.
func (d *DataForSEO) Get(ctx context.Context, uri string) (any, error) {
	return d.call(ctx, "GET", uri, nil)
}

func (d *DataForSEO) task(ctx context.Context, uri string, task Object) (any, error) {
	return d.Post(ctx, uri, []Object{task})
}

func (l Locale) task(fields Object) Object {
	fields["location_code"] = l.LocationCode
	fields["language_code"] = l.LanguageCode
	return fields
}

// SERP is Google SERP.
func (d *DataForSEO) SERP() SERP { return SERP{d} }

// Keywords is Google Ads keyword data and Google Trends.
func (d *DataForSEO) Keywords() Keywords { return Keywords{d} }

// Backlinks is live backlink data.
func (d *DataForSEO) Backlinks() Backlinks { return Backlinks{d} }

// OnPage is the instant on-page audit.
func (d *DataForSEO) OnPage() OnPage { return OnPage{d} }

// Labs is DataForSEO Labs (Google).
func (d *DataForSEO) Labs() Labs { return Labs{d} }

type SERP struct{ d *DataForSEO }

func (s SERP) Google(ctx context.Context, keyword, locationName, languageName string) (any, error) {
	return s.d.task(ctx, "/serp/google/organic/live/regular",
		Object{"keyword": keyword, "location_name": locationName, "language_name": languageName})
}

func (s SERP) Locations(ctx context.Context) (any, error) {
	return s.d.Get(ctx, "/serp/google/locations")
}

func (s SERP) Languages(ctx context.Context) (any, error) {
	return s.d.Get(ctx, "/serp/google/languages")
}

type Keywords struct{ d *DataForSEO }

func (k Keywords) Volume(ctx context.Context, keywords []string, locale Locale) (any, error) {
	return k.d.task(ctx, "/keywords_data/google_ads/search_volume/live", locale.task(Object{"keywords": keywords}))
}

func (k Keywords) ForSite(ctx context.Context, target string, locale Locale) (any, error) {
	return k.d.task(ctx, "/keywords_data/google_ads/keywords_for_site/live", locale.task(Object{"target": target}))
}

func (k Keywords) ForKeywords(ctx context.Context, keywords []string, locale Locale) (any, error) {
	return k.d.task(ctx, "/keywords_data/google_ads/keywords_for_keywords/live", locale.task(Object{"keywords": keywords}))
}

func (k Keywords) Trends(ctx context.Context, keywords []string, locale Locale) (any, error) {
	return k.d.task(ctx, "/keywords_data/google_trends/explore/live", locale.task(Object{"keywords": keywords}))
}

type Backlinks struct{ d *DataForSEO }

func (b Backlinks) Summary(ctx context.Context, target string) (any, error) {
	return b.d.task(ctx, "/backlinks/summary/live", Object{"target": target, "backlinks_status_type": "live"})
}

// List lists backlinks; mode is as_is, one_per_domain or one_per_anchor.
func (b Backlinks) List(ctx context.Context, target, mode string, limit int) (any, error) {
	return b.d.task(ctx, "/backlinks/backlinks/live",
		Object{"target": target, "mode": mode, "limit": limit, "backlinks_status_type": "live"})
}

func (b Backlinks) ReferringDomains(ctx context.Context, target string, limit int) (any, error) {
	return b.d.task(ctx, "/backlinks/referring_domains/live", Object{"target": target, "limit": limit})
}

func (b Backlinks) Anchors(ctx context.Context, target string, limit int) (any, error) {
	return b.d.task(ctx, "/backlinks/anchors/live", Object{"target": target, "limit": limit})
}

func (b Backlinks) Index(ctx context.Context) (any, error) {
	return b.d.Get(ctx, "/backlinks/index")
}

type OnPage struct{ d *DataForSEO }

func (o OnPage) Audit(ctx context.Context, url string, enableJavaScript bool) (any, error) {
	return o.d.task(ctx, "/on_page/instant_pages", Object{"url": url, "enable_javascript": enableJavaScript})
}

type Labs struct{ d *DataForSEO }

func (l Labs) Competitors(ctx context.Context, target string, locale Locale, limit int) (any, error) {
	return l.d.task(ctx, "/dataforseo_labs/google/competitors_domain/live",
		locale.task(Object{"target": target, "limit": limit}))
}

func (l Labs) RankedKeywords(ctx context.Context, target string, locale Locale, limit int) (any, error) {
	return l.d.task(ctx, "/dataforseo_labs/google/ranked_keywords/live",
		locale.task(Object{"target": target, "limit": limit}))
}

// DomainIntersection finds keywords several domains rank for together (target1, target2, ...).
func (l Labs) DomainIntersection(ctx context.Context, targets []string, locale Locale, limit int) (any, error) {
	task := locale.task(Object{"limit": limit})
	for i, target := range targets {
		task["target"+strconv.Itoa(i+1)] = target
	}
	return l.d.task(ctx, "/dataforseo_labs/google/domain_intersection/live", task)
}
