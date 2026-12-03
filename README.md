![Laravel Go DataForSEO](banners/laravel-go-dataforseo.png)

# Laravel Go DataForSEO

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-dataforseo?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-dataforseo/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-dataforseo/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-dataforseo/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-dataforseo?style=flat-square)](LICENSE.md)

[DataForSEO](https://dataforseo.com) v3 API client for [Laravel for Go](https://laravel.com/go). It covers Google SERP, keyword data (Google Ads search volume and Google Trends), live backlinks, the instant on-page audit and DataForSEO Labs. It's built on the framework's HTTP client, so `httpclienttest` fakes work in your tests.

Go port of [jeffersongoncalves/laravel-dataforseo](https://github.com/jeffersongoncalves/laravel-dataforseo).

> Laravel for Go is in beta (0.x). This package follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-dataforseo
```

```go
import dataforseo "github.com/jeffersongoncalves/laravel-go-dataforseo"

laravel.Options{
	Packages: []laravel.Package{dataforseo.New()},
}
```

## Configuration

| Env | Default |
|---|---|
| `DATAFORSEO_LOGIN` | none (HTTP basic auth) |
| `DATAFORSEO_PASSWORD` | none |
| `DATAFORSEO_BASE_URL` | `https://api.dataforseo.com/v3` |

## Usage

```go
func research(r *web.Request) *web.Response {
	d4s := dataforseo.From(r)
	br := dataforseo.Locale{LocationCode: 2076, LanguageCode: "pt"} // or dataforseo.DefaultLocale (US, en)

	d4s.SERP().Google(r, "laravel", "United States", "English")
	d4s.Keywords().Volume(r, []string{"laravel", "rust"}, br)
	d4s.Keywords().ForSite(r, "laravel.com", br)
	d4s.Backlinks().List(r, "laravel.com", "one_per_domain", 100)
	d4s.OnPage().Audit(r, "https://laravel.com", true)
	d4s.Labs().DomainIntersection(r, []string{"a.com", "b.com"}, br, 10)
	// ...
}
```

Also available:

- `SERP().Locations` / `Languages`
- `Keywords().ForKeywords` / `Trends`
- `Backlinks().Summary` / `ReferringDomains` / `Anchors` / `Index`
- `Labs().Competitors` / `RankedKeywords`
- `Post(ctx, uri, tasks)` and `Get(ctx, uri)` for any other endpoint

Every task endpoint posts the one-task JSON array DataForSEO expects.

## Errors

Every call returns the decoded JSON (`any`). The PHP package returns `null` on failure. Here you get an error instead:

- `*dataforseo.APIError{Status, Message}` for a non-2xx answer. `Message` is DataForSEO's `status_message`, or the raw body when there isn't one.
- The HTTP client's own errors for transport failures.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
