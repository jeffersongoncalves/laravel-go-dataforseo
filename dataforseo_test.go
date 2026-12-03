package dataforseo_test

import (
	"encoding/json"
	"errors"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	dataforseo "github.com/jeffersongoncalves/laravel-go-dataforseo"
)

func newApp(t *testing.T, env map[string]string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{dataforseo.New()}}, laraveltest.Env(env))
}

func TestPostsTaskArraysWithBasicAuth(t *testing.T) {
	client := newApp(t, map[string]string{"DATAFORSEO_LOGIN": "me", "DATAFORSEO_PASSWORD": "pw"})
	fake := httpclienttest.New(client).Respond("*", httpclienttest.JSON(map[string]any{"status_code": 20000, "tasks": []any{}}))
	d := dataforseo.From(client.Context())

	locale := dataforseo.Locale{LocationCode: 2076, LanguageCode: "pt"}
	if _, err := d.Labs().DomainIntersection(client.Context(), []string{"a.com", "b.com"}, locale, 10); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		var body []map[string]any
		_ = json.Unmarshal(req.Body, &body)
		return req.URL == "https://api.dataforseo.com/v3/dataforseo_labs/google/domain_intersection/live" &&
			req.HasHeader("Authorization", "Basic bWU6cHc=") &&
			len(body) == 1 && len(body[0]) == 5 && body[0]["target1"] == "a.com" && body[0]["target2"] == "b.com" &&
			body[0]["location_code"] == float64(2076) && body[0]["language_code"] == "pt" && body[0]["limit"] == float64(10)
	})
}

func TestErrorsUseStatusMessage(t *testing.T) {
	client := newApp(t, map[string]string{"DATAFORSEO_BASE_URL": "http://d4s.test/v3"})
	fake := httpclienttest.New(client).
		Respond("*/serp/*", httpclienttest.JSON(map[string]any{"status_message": "Auth failed"}).WithStatus(401)).
		Respond("*", httpclienttest.JSON(map[string]any{}))
	d := dataforseo.From(client.Context())

	var apiErr *dataforseo.APIError
	_, err := d.SERP().Locations(client.Context())
	if !errors.As(err, &apiErr) || apiErr.Status != 401 || apiErr.Message != "Auth failed" {
		t.Errorf("err = %v", err)
	}
	if _, err := d.Backlinks().Index(client.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.URL == "http://d4s.test/v3/backlinks/index" && req.Method == "GET"
	})
}
