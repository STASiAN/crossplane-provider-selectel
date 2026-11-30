package clients

import (
	"context"
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	sdkschema "github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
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
	c := &providerCache{version: "test", providers: map[[sha256.Size]byte]*sdkschema.Provider{}}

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
