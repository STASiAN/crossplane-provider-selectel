package config

import (
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Terraform resources that other resources refer to by ID.
const (
	tfProject         = "selectel_vpc_project_v2"
	tfNetwork         = "selectel_vpc_network_v2"
	tfSubnet          = "selectel_vpc_network_subnet_v2"
	tfPort            = "selectel_vpc_port_v2"
	tfRouter          = "selectel_vpc_router_v2"
	tfFloatingIP      = "selectel_vpc_floatingip_v2"
	tfSecGroup        = "selectel_vpc_secgroup_v2"
	tfVolume          = "selectel_compute_volume_v3"
	tfImage           = "selectel_compute_image_v2"
	tfShare           = "selectel_filestorage_share_v2"
	tfServiceUser     = "selectel_iam_serviceuser_v1"
	tfGroup           = "selectel_iam_group_v1"
	tfSAMLFederation  = "selectel_iam_saml_federation_v1"
	tfOIDCFederation  = "selectel_iam_oidc_federation_v1"
	tfMKSCluster      = "selectel_mks_cluster_v1"
	tfDNSZone         = "selectel_domains_zone_v2"
	tfPGDatastore     = "selectel_dbaas_postgresql_datastore_v1"
	tfPGDatabase      = "selectel_dbaas_postgresql_database_v1"
	tfMySQLDatastore  = "selectel_dbaas_mysql_datastore_v1"
	tfKafkaDatastore  = "selectel_dbaas_kafka_datastore_v1"
	tfClickHouse      = "selectel_dbaas_clickhouse_datastore_v2"
	tfDBaaSUser       = "selectel_dbaas_user_v1"
	tfRegistry        = "selectel_craas_registry_v1"
	tfDedicatedSubnet = "selectel_dedicated_private_subnet_v1"
	tfGlobalRouter    = "selectel_global_router_router_v1"
	tfGRVPCNetwork    = "selectel_global_router_vpc_network_v1"
	tfGRDedicatedNet  = "selectel_global_router_dedicated_network_v1"
)

// commonReferences lists the arguments that hold the ID (the external name)
// of the same kind of resource wherever they appear. Upjet generates a *Ref
// and a *Selector field (or *Refs and *Selector for lists) for each of them.
var commonReferences = map[string]string{
	"project_id":        tfProject,
	"target_project_id": tfProject,
	// The project that receives access to a shared image.
	"member_id":       tfProject,
	"role.project_id": tfProject,

	"os_network_id":      tfNetwork,
	"os_subnet_id":       tfSubnet,
	"fixed_ip.subnet_id": tfSubnet,
	"port_id":            tfPort,
	"internal_port_id":   tfPort,
	"floatingip_id":      tfFloatingIP,
	"security_group_id":  tfSecGroup,
	"security_group_ids": tfSecGroup,
	"remote_group_id":    tfSecGroup,

	"source_volume_id": tfVolume,
	"image_id":         tfImage,
	"share_id":         tfShare,

	"group_id":                        tfGroup,
	"group_mapping.internal_group_id": tfGroup,

	"cluster_id":        tfMKSCluster,
	"owner_id":          tfDBaaSUser,
	"registry_ids":      tfRegistry,
	"private_subnet_id": tfDedicatedSubnet,
}

// resourceReferences lists the arguments whose target depends on the resource
// they belong to: `network_id`, `subnet_id`, `router_id`, `zone_id`,
// `datastore_id`, `database_id`, `user_id` and `federation_id` name different
// kinds of objects across the Selectel products.
//
// Arguments left out on purpose stay plain IDs because their target is
// ambiguous or not a managed resource:
//   - `datastore_id` (and `database_id`) of selectel_dbaas_user_v1,
//     selectel_dbaas_grant_v1 and selectel_dbaas_firewall_v1, which apply to
//     any datastore engine;
//   - `subnet_id` of the datastores, which is either a private subnet or the
//     `subnet_id` attribute of a public subnet;
//   - `user_ids` of selectel_iam_group_membership_v1, which mixes users and
//     service users;
//   - `object_id` of selectel_vpc_rbac_policy_v2, a network or a security
//     group;
//   - `zone_id` of the global router networks, `external_network_id`,
//     `location_id`, `flavor_id`, `type_id` and the like, which come from data
//     sources.
var resourceReferences = map[string]map[string]string{
	"selectel_vpc_network_subnet_v2":       {"network_id": tfNetwork},
	"selectel_vpc_port_v2":                 {"network_id": tfNetwork},
	"selectel_vpc_network_subnet_route_v2": {"subnet_id": tfSubnet},
	"selectel_vpc_router_interface_v2":     {"router_id": tfRouter, "subnet_id": tfSubnet},
	"selectel_vpc_router_route_v2":         {"router_id": tfRouter},
	"selectel_vpc_router_routes_v2":        {"router_id": tfRouter},
	"selectel_vpc_keypair_v2":              {"user_id": tfServiceUser},

	"selectel_filestorage_share_v2":   {"network_id": tfNetwork, "subnet_id": tfSubnet},
	"selectel_private_dns_service_v1": {"network_id": tfNetwork},
	"selectel_mks_cluster_v1":         {"network_id": tfNetwork, "subnet_id": tfSubnet},

	"selectel_iam_s3_credentials_v1":                 {"user_id": tfServiceUser},
	"selectel_iam_saml_federation_certificate_v1":    {"federation_id": tfSAMLFederation},
	"selectel_iam_saml_federation_group_mappings_v1": {"federation_id": tfSAMLFederation},
	"selectel_iam_oidc_federation_group_mappings_v1": {"federation_id": tfOIDCFederation},

	"selectel_domains_rrset_v2": {"zone_id": tfDNSZone},

	"selectel_dbaas_postgresql_database_v1":                 {"datastore_id": tfPGDatastore},
	"selectel_dbaas_postgresql_extension_v1":                {"datastore_id": tfPGDatastore, "database_id": tfPGDatabase},
	"selectel_dbaas_postgresql_logical_replication_slot_v1": {"datastore_id": tfPGDatastore, "database_id": tfPGDatabase},
	"selectel_dbaas_mysql_database_v1":                      {"datastore_id": tfMySQLDatastore},
	"selectel_dbaas_kafka_topic_v1":                         {"datastore_id": tfKafkaDatastore},
	"selectel_dbaas_kafka_acl_v1":                           {"datastore_id": tfKafkaDatastore, "user_id": tfDBaaSUser},
	"selectel_dbaas_clickhouse_shard_group_v2":              {"datastore_id": tfClickHouse},
	"selectel_dbaas_grant_v1":                               {"user_id": tfDBaaSUser},

	"selectel_global_router_vpc_network_v1":       {"router_id": tfGlobalRouter},
	"selectel_global_router_dedicated_network_v1": {"router_id": tfGlobalRouter},
	"selectel_global_router_static_route_v1":      {"router_id": tfGlobalRouter},
	"selectel_global_router_vpc_subnet_v1":        {"network_id": tfGRVPCNetwork},
	"selectel_global_router_dedicated_subnet_v1":  {"network_id": tfGRDedicatedNet},
}

// references returns the references of the given resource: argument path to
// the Terraform resource it identifies.
func references(r *config.Resource) map[string]string {
	refs := map[string]string{}
	for arg, target := range commonReferences {
		if !hasArgument(r.TerraformResource, arg) {
			continue
		}
		refs[arg] = target
	}
	for arg, target := range resourceReferences[r.Name] {
		refs[arg] = target
	}
	return refs
}

// hasArgument reports whether the (possibly nested) argument exists and can
// be set.
func hasArgument(res *schema.Resource, path string) bool {
	head, rest, nested := strings.Cut(path, ".")
	s, ok := res.Schema[head]
	if !ok {
		return false
	}
	if !nested {
		return s.Required || s.Optional
	}
	child, ok := s.Elem.(*schema.Resource)
	return ok && hasArgument(child, rest)
}

// References wires the ID arguments of every resource to the resources they
// identify.
func References() config.ResourceOption {
	return func(r *config.Resource) {
		for arg, target := range references(r) {
			r.References[arg] = config.Reference{TerraformName: target}
		}
	}
}
