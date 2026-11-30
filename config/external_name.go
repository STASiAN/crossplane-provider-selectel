package config

import (
	"context"
	"fmt"

	"github.com/crossplane/upjet/v2/pkg/config"
)

// idFunc derives the Terraform ID of a resource from its parameters.
type idFunc func(params map[string]any) string

// deterministicID is the external name configuration of resources whose
// Terraform ID is built from their arguments only, and whose Read reports a
// missing object as such. The ID is derived from the parameters until the
// external name is known, so the first observation finds an existing object
// (and adopts it) or reports it missing, which leads to its creation. The
// external name is the Terraform ID afterwards.
func deterministicID(fn idFunc) config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetIDFn = func(_ context.Context, externalName string, params map[string]any, _ map[string]any) (string, error) {
		if externalName != "" {
			return externalName, nil
		}
		return fn(params), nil
	}
	return e
}

// str returns the string parameter at key, or "" if it is not set.
func str(params map[string]any, key string) string {
	if v, ok := params[key].(string); ok {
		return v
	}
	return ""
}

// keypairID mirrors the <user_id>/<name> ID of selectel_vpc_keypair_v2. It is
// empty, which stands for "not created yet", until both parts are known.
func keypairID(params map[string]any) string {
	userID, name := str(params, "user_id"), str(params, "name")
	if userID == "" || name == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s", userID, name)
}

// ExternalNameConfigs contains all external name configurations for this
// provider. This map also acts as the include list: a Terraform resource that
// is not listed here is not generated (see ExcludedResources for those left
// out on purpose).
//
// The external name is always the Terraform ID. Selectel assigns most
// identifiers server-side, so IdentifierFromProvider is the rule: the object
// is created first and its ID is recorded afterwards. The comments give the ID
// format of each resource, which is what the crossplane.io/external-name
// annotation must hold to adopt an existing object.
var ExternalNameConfigs = map[string]config.ExternalName{
	// Projects and account-level VPC objects (Resell API).
	"selectel_vpc_project_v2": config.IdentifierFromProvider, // project ID (hex)
	// <user_id>/<name>; Read lists the key pairs of the user and reports a
	// missing one, so an existing key pair is adopted.
	"selectel_vpc_keypair_v2":       deterministicID(keypairID),
	"selectel_vpc_license_v2":       config.IdentifierFromProvider, // numeric license ID
	"selectel_vpc_floatingip_v2":    config.IdentifierFromProvider, // floating IP UUID
	"selectel_vpc_public_subnet_v2": config.IdentifierFromProvider, // numeric subnet ID
	"selectel_vpc_public_port_v1":   config.IdentifierFromProvider, // port UUID

	// Cloud networking (OpenStack Networking API). The association kinds
	// reuse the ID of the object they attach to, and the single route kinds
	// combine the parent ID with the route; Create is what attaches them, so
	// they are created first as well.
	"selectel_vpc_network_v2":                 config.IdentifierFromProvider, // network UUID
	"selectel_vpc_network_subnet_v2":          config.IdentifierFromProvider, // subnet UUID
	"selectel_vpc_network_subnet_route_v2":    config.IdentifierFromProvider, // <subnet_id>-route-<destination_cidr>-<next_hop>
	"selectel_vpc_port_v2":                    config.IdentifierFromProvider, // port UUID
	"selectel_vpc_port_forwarding_v2":         config.IdentifierFromProvider, // port forwarding rule UUID
	"selectel_vpc_port_secgroup_associate_v2": config.IdentifierFromProvider, // port UUID
	"selectel_vpc_floatingip_associate_v2":    config.IdentifierFromProvider, // floating IP UUID
	"selectel_vpc_router_v2":                  config.IdentifierFromProvider, // router UUID
	"selectel_vpc_router_interface_v2":        config.IdentifierFromProvider, // UUID of the router port
	"selectel_vpc_router_route_v2":            config.IdentifierFromProvider, // <router_id>-route-<destination_cidr>-<next_hop>
	"selectel_vpc_router_routes_v2":           config.IdentifierFromProvider, // router UUID
	"selectel_vpc_rbac_policy_v2":             config.IdentifierFromProvider, // RBAC policy UUID
	"selectel_vpc_secgroup_v2":                config.IdentifierFromProvider, // security group UUID
	"selectel_vpc_secgroup_rule_v2":           config.IdentifierFromProvider, // rule UUID

	// Cloud servers: volumes, images and file storage (Plugin Framework).
	"selectel_compute_volume_v3":              config.IdentifierFromProvider, // volume UUID
	"selectel_compute_image_v2":               config.IdentifierFromProvider, // image UUID
	"selectel_compute_image_access_v2":        config.IdentifierFromProvider, // <image_id>/<member_id>
	"selectel_compute_image_access_accept_v2": config.IdentifierFromProvider, // <image_id>/<member_id>
	"selectel_filestorage_share_v2":           config.IdentifierFromProvider, // share UUID
	"selectel_filestorage_share_access_v2":    config.IdentifierFromProvider, // access rule UUID

	// IAM.
	"selectel_iam_user_v1":                           config.IdentifierFromProvider, // user ID
	"selectel_iam_serviceuser_v1":                    config.IdentifierFromProvider, // service user ID
	"selectel_iam_group_v1":                          config.IdentifierFromProvider, // group ID
	"selectel_iam_group_membership_v1":               config.IdentifierFromProvider, // group ID
	"selectel_iam_s3_credentials_v1":                 config.IdentifierFromProvider, // access key
	"selectel_iam_saml_federation_v1":                config.IdentifierFromProvider, // federation ID
	"selectel_iam_saml_federation_certificate_v1":    config.IdentifierFromProvider, // certificate ID
	"selectel_iam_saml_federation_group_mappings_v1": config.IdentifierFromProvider, // federation ID
	"selectel_iam_oidc_federation_v1":                config.IdentifierFromProvider, // federation ID
	"selectel_iam_oidc_federation_group_mappings_v1": config.IdentifierFromProvider, // federation ID

	// Managed Kubernetes.
	"selectel_mks_cluster_v1":   config.IdentifierFromProvider, // cluster UUID
	"selectel_mks_nodegroup_v1": config.IdentifierFromProvider, // <cluster_id>/<nodegroup_id>

	// DNS hosting.
	"selectel_domains_zone_v2":  config.IdentifierFromProvider, // zone UUID
	"selectel_domains_rrset_v2": config.IdentifierFromProvider, // RRSet UUID

	// Managed databases.
	"selectel_dbaas_postgresql_datastore_v1":                config.IdentifierFromProvider, // datastore UUID
	"selectel_dbaas_postgresql_database_v1":                 config.IdentifierFromProvider, // database UUID
	"selectel_dbaas_postgresql_extension_v1":                config.IdentifierFromProvider, // extension UUID
	"selectel_dbaas_postgresql_logical_replication_slot_v1": config.IdentifierFromProvider, // slot UUID
	"selectel_dbaas_mysql_datastore_v1":                     config.IdentifierFromProvider, // datastore UUID
	"selectel_dbaas_mysql_database_v1":                      config.IdentifierFromProvider, // database UUID
	"selectel_dbaas_redis_datastore_v1":                     config.IdentifierFromProvider, // datastore UUID
	"selectel_dbaas_kafka_datastore_v1":                     config.IdentifierFromProvider, // datastore UUID
	"selectel_dbaas_kafka_topic_v1":                         config.IdentifierFromProvider, // topic UUID
	"selectel_dbaas_kafka_acl_v1":                           config.IdentifierFromProvider, // ACL UUID
	"selectel_dbaas_clickhouse_datastore_v2":                config.IdentifierFromProvider, // datastore UUID
	"selectel_dbaas_clickhouse_shard_group_v2":              config.IdentifierFromProvider, // shard group UUID
	"selectel_dbaas_opensearch_datastore_v2":                config.IdentifierFromProvider, // datastore UUID
	"selectel_dbaas_user_v1":                                config.IdentifierFromProvider, // user UUID
	"selectel_dbaas_grant_v1":                               config.IdentifierFromProvider, // grant UUID
	"selectel_dbaas_firewall_v1":                            config.IdentifierFromProvider, // checksum of the datastore ID and the addresses
	"selectel_dbaas_prometheus_metric_token_v1":             config.IdentifierFromProvider, // token UUID

	// Container Registry.
	"selectel_craas_registry_v1": config.IdentifierFromProvider, // registry UUID
	"selectel_craas_token_v2":    config.IdentifierFromProvider, // token UUID

	// Secrets Manager.
	"selectel_secretsmanager_secret_v1":      config.IdentifierFromProvider, // <project_id>/<key>
	"selectel_secretsmanager_certificate_v1": config.IdentifierFromProvider, // certificate UUID

	// Dedicated servers.
	"selectel_dedicated_server_v1":         config.IdentifierFromProvider, // server UUID
	"selectel_dedicated_ssh_keys_v1":       config.IdentifierFromProvider, // SSH key ID
	"selectel_dedicated_private_subnet_v1": config.IdentifierFromProvider, // subnet UUID

	// Backups in the cloud platform.
	"selectel_cloudbackup_plan_v2": config.IdentifierFromProvider, // plan UUID

	// Global router.
	"selectel_global_router_router_v1":            config.IdentifierFromProvider, // router UUID
	"selectel_global_router_vpc_network_v1":       config.IdentifierFromProvider, // global router network UUID
	"selectel_global_router_vpc_subnet_v1":        config.IdentifierFromProvider, // global router subnet UUID
	"selectel_global_router_dedicated_network_v1": config.IdentifierFromProvider, // global router network UUID
	"selectel_global_router_dedicated_subnet_v1":  config.IdentifierFromProvider, // global router subnet UUID
	"selectel_global_router_static_route_v1":      config.IdentifierFromProvider, // static route UUID

	// Private DNS.
	"selectel_private_dns_service_v1": config.IdentifierFromProvider, // service UUID
	"selectel_private_dns_zone_v1":    config.IdentifierFromProvider, // zone UUID
}

// ExcludedResources lists the Terraform resources that are left out on
// purpose, with the reason. All of them are deprecated upstream and have a
// replacement that is generated.
var ExcludedResources = map[string]string{
	"selectel_vpc_subnet_v2":      "deprecated upstream, replaced by selectel_vpc_public_subnet_v2",
	"selectel_domains_domain_v1":  "deprecated upstream, replaced by selectel_domains_zone_v2",
	"selectel_domains_record_v1":  "deprecated upstream, replaced by selectel_domains_rrset_v2",
	"selectel_dbaas_datastore_v1": "deprecated upstream, replaced by the selectel_dbaas_<engine>_datastore_* resources",
	"selectel_dbaas_database_v1":  "deprecated upstream, replaced by the selectel_dbaas_<engine>_database_v1 resources",
	"selectel_dbaas_extension_v1": "deprecated upstream, replaced by selectel_dbaas_postgresql_extension_v1",
	"selectel_craas_token_v1":     "deprecated upstream, replaced by selectel_craas_token_v2",
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
		}
	}
}
