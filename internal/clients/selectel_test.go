package clients

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/terraform-providers/terraform-provider-selectel/selectel"
)

func TestProviderConfiguration(t *testing.T) {
	got, err := providerConfiguration(map[string]any{
		"auth_url":    " https://cloud.api.selcloud.ru/identity/v3/ ",
		"auth_region": "ru-9",
		// The account ID is a number, easily written unquoted.
		"domain_name":      float64(123456),
		"username":         "crossplane",
		"password":         " s3cret ",
		"user_domain_name": "",
		"project_id":       nil,
		"region":           "ru-3",
		"unknown":          "ignored",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"auth_url":    "https://cloud.api.selcloud.ru/identity/v3/",
		"auth_region": "ru-9",
		"domain_name": "123456",
		"username":    "crossplane",
		"password":    " s3cret ",
		"region":      "ru-3",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}
}

func TestProviderConfigurationErrors(t *testing.T) {
	_, err := providerConfiguration(map[string]any{"username": "crossplane", "password": "s3cret"})
	if err == nil {
		t.Fatal("missing required keys are accepted")
	}
	for _, k := range []string{"auth_url", "auth_region", "domain_name"} {
		if !strings.Contains(err.Error(), k) {
			t.Errorf("error %q does not name the missing key %s", err, k)
		}
	}
	for _, k := range []string{"username", "password"} {
		if strings.Contains(err.Error(), k) {
			t.Errorf("error %q names the key %s, which is set", err, k)
		}
	}

	_, err = providerConfiguration(map[string]any{"domain_name": []any{"123456"}})
	if err == nil || !strings.Contains(err.Error(), "domain_name") {
		t.Errorf("got error %v for a list value, want one naming domain_name", err)
	}
}

func TestProviderCache(t *testing.T) {
	ctx := context.Background()
	cfg := map[string]any{
		"auth_url":         "https://cloud.api.selcloud.ru/identity/v3/",
		"auth_region":      "ru-9",
		"domain_name":      "123456",
		"username":         "crossplane",
		"password":         "s3cret",
		"user_domain_name": "654321",
		"project_id":       "0123456789abcdef0123456789abcdef",
		"region":           "ru-3",
	}
	c := newProviderCache("test", providerTTL)

	p, err := c.get(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// The meta of the SDKv2 provider is what both the SDKv2 resources and the
	// Plugin Framework provider use as the client.
	meta, ok := p.Meta().(*selectel.Config)
	if !ok {
		t.Fatalf("got provider meta %T, want *selectel.Config", p.Meta())
	}
	if meta.AuthURL != cfg["auth_url"] || meta.AuthRegion != "ru-9" || meta.DomainName != "123456" ||
		meta.Username != "crossplane" || meta.Password != "s3cret" || meta.UserDomainName != "654321" ||
		meta.ProjectID != cfg["project_id"] || meta.Region != "ru-3" {
		t.Errorf("provider is configured with %+v", meta)
	}

	again, err := c.get(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if again != p {
		t.Error("the same configuration is configured twice")
	}

	other := map[string]any{}
	for k, v := range cfg {
		other[k] = v
	}
	other["password"] = "rotated"
	rotated, err := c.get(ctx, other)
	if err != nil {
		t.Fatal(err)
	}
	if rotated == p {
		t.Error("a changed password reuses the provider of the old one")
	}
	if got := rotated.Meta().(*selectel.Config).Password; got != "rotated" {
		t.Errorf("got password %q, want the rotated one", got)
	}
}

// The provider of a configuration is replaced once it is ttl old, so that
// its Keystone tokens are issued again, and expired entries are dropped.
func TestProviderCacheExpiry(t *testing.T) {
	ctx := context.Background()
	cfg := map[string]any{
		"auth_url":    "https://cloud.api.selcloud.ru/identity/v3/",
		"auth_region": "ru-9",
		"domain_name": "123456",
		"username":    "crossplane",
		"password":    "s3cret",
	}
	now := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC)
	c := newProviderCache("test", time.Hour)
	c.now = func() time.Time { return now }

	p, err := c.get(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(59 * time.Minute)
	if again, err := c.get(ctx, cfg); err != nil || again != p {
		t.Fatalf("got %p, %v within the ttl, want the cached provider %p", again, err, p)
	}

	other := map[string]any{}
	for k, v := range cfg {
		other[k] = v
	}
	other["password"] = "rotated"
	if _, err := c.get(ctx, other); err != nil {
		t.Fatal(err)
	}

	now = now.Add(time.Minute)
	renewed, err := c.get(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if renewed == p {
		t.Error("the provider is reused after the ttl")
	}
	// The entry of the rotated password is 1m old and stays; nothing else.
	if len(c.providers) != 2 {
		t.Errorf("got %d cached providers, want 2", len(c.providers))
	}

	now = now.Add(time.Hour)
	if _, err := c.get(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if len(c.providers) != 1 {
		t.Errorf("got %d cached providers after the rotated one expired, want 1", len(c.providers))
	}
}
