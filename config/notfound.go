package config

import (
	"context"
	"regexp"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// notFoundPatterns match the errors that the upstream Read functions return
// for an object that no longer exists. About half of the SDKv2 resources
// (global router, DBaaS, IAM, DNS among them) do not clear the ID on a 404 as
// Terraform expects: they wrap the client error into a plain string with
// errGettingObject, so the error type is lost and only its text is left.
//
// One pattern per API client, each as narrow as its message allows:
//   - globalrouter-go: "got the 404 status code from the server";
//   - dbaas-go: DBaaSAPIError, "Not Found: <message>. Code: 404";
//   - iam-go: "iam-go: error — USER_NOT_FOUND: <desc>" and the other
//     *_NOT_FOUND codes;
//   - selectel_iam_s3_credentials_v1 lists the keys of a user and reports a
//     missing one as "S3 Credentials with ID <id> not found";
//   - selectel_global_router_router_v1 reports an empty response as
//     "can't find router";
//   - selectel_domains_zone_v2 looks the zone up by its name and reports a
//     missing one as "zone not found". Without a name the lookup says nothing
//     about the zone, so the message counts only when it carries a name;
//   - domains-go: "object not found", for an rrset or its zone;
//   - private-dns-go passes on the message of the API, "Not found".
var notFoundPatterns = regexp.MustCompile(
	`got the 404 status code from the server` +
		`|Not Found: .*Code: 404` +
		`|iam-go: error — [A-Z_]+_NOT_FOUND:` +
		`|S3 Credentials with ID \S+ not found` +
		`|can't find router` +
		`|error getting zone '[^']+': zone not found` +
		`|error getting rrset '[^']+': object not found` +
		`|error getting private-dns-(zone|service) '[^']+': Not found\s*$`,
)

// isNotFound reports whether every error of diags says that the object does
// not exist. Warnings are ignored.
func isNotFound(diags diag.Diagnostics) bool {
	found := false
	for _, d := range diags {
		if d.Severity != diag.Error {
			continue
		}
		if !notFoundPatterns.MatchString(d.Summary + " " + d.Detail) {
			return false
		}
		found = true
	}
	return found
}

// readTreatingNotFoundAsGone wraps a Read function so that a "not found"
// error clears the ID instead of failing, which is how Terraform (and upjet,
// which calls Read to observe an object and to confirm its deletion) learns
// that the object is gone.
func readTreatingNotFoundAsGone(read schema.ReadContextFunc) schema.ReadContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, meta any) diag.Diagnostics {
		diags := read(ctx, d, meta)
		if isNotFound(diags) {
			d.SetId("")
			return nil
		}
		return diags
	}
}

// NotFoundOnRead makes the Read of every SDKv2 resource report a missing
// object as such. Without it a managed resource whose object was deleted
// outside Crossplane stays in ReconcileError, and one with
// deletionPolicy: Delete never finishes deleting, because the Read after the
// delete fails instead of reporting the object gone.
func NotFoundOnRead() ujconfig.ResourceOption {
	return func(r *ujconfig.Resource) {
		if r.TerraformPluginFrameworkResource != nil || r.TerraformResource == nil || r.TerraformResource.ReadContext == nil {
			return
		}
		r.TerraformResource.ReadContext = readTreatingNotFoundAsGone(r.TerraformResource.ReadContext)
	}
}
