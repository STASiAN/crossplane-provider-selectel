package config

import "github.com/crossplane/upjet/v2/pkg/config"

// kindMap places every resource in the root API group
// (selectel.crossplane.io / selectel.m.crossplane.io) with a fully descriptive
// kind, instead of upjet's default word-splitting which would produce groups
// like "vpc" with kind "RouterInterfaceV2" or "dbaas" with kind
// "PostgresqlDatastoreV1". The API version suffix of the Terraform resource
// name is dropped: only one version of each resource is generated.
var kindMap = map[string]string{
	"selectel_vpc_project_v2":       "VPCProject",
	"selectel_vpc_keypair_v2":       "VPCKeypair",
	"selectel_vpc_license_v2":       "VPCLicense",
	"selectel_vpc_floatingip_v2":    "VPCFloatingIP",
	"selectel_vpc_public_subnet_v2": "VPCPublicSubnet",
	"selectel_vpc_public_port_v1":   "VPCPublicPort",

	"selectel_vpc_network_v2":                 "VPCNetwork",
	"selectel_vpc_network_subnet_v2":          "VPCNetworkSubnet",
	"selectel_vpc_network_subnet_route_v2":    "VPCNetworkSubnetRoute",
	"selectel_vpc_port_v2":                    "VPCPort",
	"selectel_vpc_port_forwarding_v2":         "VPCPortForwarding",
	"selectel_vpc_port_secgroup_associate_v2": "VPCPortSecurityGroupAssociation",
	"selectel_vpc_floatingip_associate_v2":    "VPCFloatingIPAssociation",
	"selectel_vpc_router_v2":                  "VPCRouter",
	"selectel_vpc_router_interface_v2":        "VPCRouterInterface",
	"selectel_vpc_router_route_v2":            "VPCRouterRoute",
	"selectel_vpc_router_routes_v2":           "VPCRouterRoutes",
	"selectel_vpc_rbac_policy_v2":             "VPCRBACPolicy",
	"selectel_vpc_secgroup_v2":                "VPCSecurityGroup",
	"selectel_vpc_secgroup_rule_v2":           "VPCSecurityGroupRule",

	"selectel_compute_volume_v3":              "ComputeVolume",
	"selectel_compute_image_v2":               "ComputeImage",
	"selectel_compute_image_access_v2":        "ComputeImageAccess",
	"selectel_compute_image_access_accept_v2": "ComputeImageAccessAccept",
	"selectel_filestorage_share_v2":           "FileStorageShare",
	"selectel_filestorage_share_access_v2":    "FileStorageShareAccess",

	"selectel_iam_user_v1":                           "IAMUser",
	"selectel_iam_serviceuser_v1":                    "IAMServiceUser",
	"selectel_iam_group_v1":                          "IAMGroup",
	"selectel_iam_group_membership_v1":               "IAMGroupMembership",
	"selectel_iam_s3_credentials_v1":                 "IAMS3Credentials",
	"selectel_iam_saml_federation_v1":                "IAMSAMLFederation",
	"selectel_iam_saml_federation_certificate_v1":    "IAMSAMLFederationCertificate",
	"selectel_iam_saml_federation_group_mappings_v1": "IAMSAMLFederationGroupMappings",
	"selectel_iam_oidc_federation_v1":                "IAMOIDCFederation",
	"selectel_iam_oidc_federation_group_mappings_v1": "IAMOIDCFederationGroupMappings",

	"selectel_mks_cluster_v1":   "MKSCluster",
	"selectel_mks_nodegroup_v1": "MKSNodeGroup",

	"selectel_domains_zone_v2":  "DNSZone",
	"selectel_domains_rrset_v2": "DNSRRSet",

	"selectel_dbaas_postgresql_datastore_v1":                "DBaaSPostgreSQLDatastore",
	"selectel_dbaas_postgresql_database_v1":                 "DBaaSPostgreSQLDatabase",
	"selectel_dbaas_postgresql_extension_v1":                "DBaaSPostgreSQLExtension",
	"selectel_dbaas_postgresql_logical_replication_slot_v1": "DBaaSPostgreSQLLogicalReplicationSlot",
	"selectel_dbaas_mysql_datastore_v1":                     "DBaaSMySQLDatastore",
	"selectel_dbaas_mysql_database_v1":                      "DBaaSMySQLDatabase",
	"selectel_dbaas_redis_datastore_v1":                     "DBaaSRedisDatastore",
	"selectel_dbaas_kafka_datastore_v1":                     "DBaaSKafkaDatastore",
	"selectel_dbaas_kafka_topic_v1":                         "DBaaSKafkaTopic",
	"selectel_dbaas_kafka_acl_v1":                           "DBaaSKafkaACL",
	"selectel_dbaas_clickhouse_datastore_v2":                "DBaaSClickHouseDatastore",
	"selectel_dbaas_clickhouse_shard_group_v2":              "DBaaSClickHouseShardGroup",
	"selectel_dbaas_opensearch_datastore_v2":                "DBaaSOpenSearchDatastore",
	"selectel_dbaas_user_v1":                                "DBaaSUser",
	"selectel_dbaas_grant_v1":                               "DBaaSGrant",
	"selectel_dbaas_firewall_v1":                            "DBaaSFirewall",
	"selectel_dbaas_prometheus_metric_token_v1":             "DBaaSPrometheusMetricToken",

	"selectel_craas_registry_v1": "ContainerRegistry",
	"selectel_craas_token_v2":    "ContainerRegistryToken",

	"selectel_secretsmanager_secret_v1":      "SecretsManagerSecret",
	"selectel_secretsmanager_certificate_v1": "SecretsManagerCertificate",

	"selectel_dedicated_server_v1":         "DedicatedServer",
	"selectel_dedicated_ssh_keys_v1":       "DedicatedSSHKey",
	"selectel_dedicated_private_subnet_v1": "DedicatedPrivateSubnet",

	"selectel_cloudbackup_plan_v2": "CloudBackupPlan",

	"selectel_global_router_router_v1":            "GlobalRouter",
	"selectel_global_router_vpc_network_v1":       "GlobalRouterVPCNetwork",
	"selectel_global_router_vpc_subnet_v1":        "GlobalRouterVPCSubnet",
	"selectel_global_router_dedicated_network_v1": "GlobalRouterDedicatedNetwork",
	"selectel_global_router_dedicated_subnet_v1":  "GlobalRouterDedicatedSubnet",
	"selectel_global_router_static_route_v1":      "GlobalRouterStaticRoute",

	"selectel_private_dns_service_v1": "PrivateDNSService",
	"selectel_private_dns_zone_v1":    "PrivateDNSZone",
}

// GroupKindOverrides moves all resources into the root group with explicit
// kinds.
func GroupKindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if k, ok := kindMap[r.Name]; ok {
			r.ShortGroup = ""
			r.Kind = k
		}
	}
}
