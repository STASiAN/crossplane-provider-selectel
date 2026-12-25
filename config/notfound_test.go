package config

import (
	"context"
	"errors"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func TestIsNotFound(t *testing.T) {
	cases := map[string]struct {
		diags diag.Diagnostics
		want  bool
	}{
		"global router 404": {
			diags: diag.Errorf("error getting global router network 'x': got the 404 status code from the server: {\"detail\":\"not found\"}"),
			want:  true,
		},
		"global router empty response": {
			diags: diag.Errorf("can't find router %q", "x"),
			want:  true,
		},
		"dbaas 404": {
			diags: diag.Errorf("error getting user 'x': Not Found: user not found. Code: 404"),
			want:  true,
		},
		"iam service user": {
			diags: diag.Errorf("error getting service user 'x': iam-go: error — USER_NOT_FOUND: user not found"),
			want:  true,
		},
		"iam s3 credentials": {
			diags: diag.Errorf("error getting S3 credentials 'k': S3 Credentials with ID k not found"),
			want:  true,
		},
		"dns zone": {
			diags: diag.Errorf("error getting zone 'example.com.': error getting zone 'example.com.': zone not found"),
			want:  true,
		},
		"dns rrset": {
			diags: diag.Errorf("error getting rrset 'zone_id: z, rrset_id: r': object not found"),
			want:  true,
		},
		"private dns zone": {
			diags: diag.Errorf("error getting private-dns-zone 'x': Not found"),
			want:  true,
		},
		"private dns service": {
			diags: diag.Errorf("error getting private-dns-service 'x': Not found"),
			want:  true,
		},
		"dns zone without a name": {
			diags: diag.Errorf("error getting zone '': error getting zone '': zone not found"),
		},
		"dns zone bad response": {
			diags: diag.Errorf("error getting zone 'example.com.': error response: unauthorized."),
		},
		"private dns other not found": {
			diags: diag.Errorf("error getting private-dns-zone 'x': Not found any valid token"),
		},
		"global router 403": {
			diags: diag.Errorf("error getting global router 'x': got the 403 status code from the server"),
		},
		"dbaas bad request": {
			diags: diag.Errorf("error getting user 'x': Bad Request: invalid id. Code: 400"),
		},
		"iam other code": {
			diags: diag.Errorf("error getting service user 'x': iam-go: error — UNAUTHORIZED: token expired"),
		},
		"not found next to another error": {
			diags: append(
				diag.Errorf("got the 404 status code from the server"),
				diag.FromErr(errors.New("connection refused"))...,
			),
		},
		"warning only": {
			diags: diag.Diagnostics{{Severity: diag.Warning, Summary: "got the 404 status code from the server"}},
		},
		"no diagnostics": {},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := isNotFound(tc.diags); got != tc.want {
				t.Errorf("isNotFound() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestReadTreatingNotFoundAsGone(t *testing.T) {
	r := &schema.Resource{Schema: map[string]*schema.Schema{"name": {Type: schema.TypeString, Optional: true}}}
	cases := map[string]struct {
		diags     diag.Diagnostics
		wantID    string
		wantDiags bool
	}{
		"not found clears the ID": {
			diags:  diag.Errorf("got the 404 status code from the server"),
			wantID: "",
		},
		"other errors are kept": {
			diags:     diag.Errorf("got the 500 status code from the server"),
			wantID:    "id",
			wantDiags: true,
		},
		"success keeps the ID": {
			wantID: "id",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			d := r.TestResourceData()
			d.SetId("id")
			read := readTreatingNotFoundAsGone(func(context.Context, *schema.ResourceData, any) diag.Diagnostics {
				return tc.diags
			})
			diags := read(context.Background(), d, nil)
			if got := d.Id(); got != tc.wantID {
				t.Errorf("ID = %q, want %q", got, tc.wantID)
			}
			if got := diags.HasError(); got != tc.wantDiags {
				t.Errorf("HasError() = %v, want %v", got, tc.wantDiags)
			}
		})
	}
}

func TestNotFoundOnRead(t *testing.T) {
	notFound := func(context.Context, *schema.ResourceData, any) diag.Diagnostics {
		return diag.Errorf("Not Found: datastore not found. Code: 404")
	}
	r := &ujconfig.Resource{TerraformResource: &schema.Resource{
		Schema:      map[string]*schema.Schema{"name": {Type: schema.TypeString, Optional: true}},
		ReadContext: notFound,
	}}
	NotFoundOnRead()(r)
	d := r.TerraformResource.TestResourceData()
	d.SetId("id")
	if diags := r.TerraformResource.ReadContext(context.Background(), d, nil); diags.HasError() || d.Id() != "" {
		t.Errorf("got %v and ID %q, want no error and an empty ID", diags, d.Id())
	}

	// The option only applies to SDKv2 resources, which all have a Read.
	for name, r := range GetProvider().Resources {
		if r.TerraformPluginFrameworkResource != nil {
			continue
		}
		if r.TerraformResource == nil || r.TerraformResource.ReadContext == nil {
			t.Errorf("%s has no SDKv2 Read", name)
		}
	}
}
