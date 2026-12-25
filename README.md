# crossplane-provider-selectel

`crossplane-provider-selectel` is a [Crossplane](https://crossplane.io/) provider
for [Selectel](https://selectel.ru/en/): cloud platform networking, volumes,
images and file storage, managed databases, Managed Kubernetes, DNS, IAM,
Container Registry, Secrets Manager, global router and dedicated servers. It is
built with [Upjet](https://github.com/crossplane/upjet) code generation from the
[selectel/selectel](https://registry.terraform.io/providers/selectel/selectel/latest)
Terraform provider (v9.8.0) and exposes XRM-conformant managed resources for the
Selectel APIs.

## Installation

Install the provider with Crossplane v2.x:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-selectel
spec:
  package: ghcr.io/stasian/crossplane-provider-selectel:v0.1.0
```

## Configuration

Create a credentials secret and a `ProviderConfig`. The credentials JSON keys
mirror the Terraform provider attributes:

| Key | Required | Meaning |
| --- | --- | --- |
| `auth_url` | yes | Keystone URL, `https://cloud.api.selcloud.ru/identity/v3/` |
| `auth_region` | yes | Pool of the Keystone and Resell API endpoints, e.g. `ru-9` |
| `domain_name` | yes | Selectel account ID |
| `username` | yes | Name of the [service user](https://docs.selectel.ru/en/control-panel-actions/users-and-roles/user-types-and-roles/) |
| `password` | yes | Password of the service user |
| `user_domain_name` | no | Account ID of the service user, when it belongs to another account |
| `project_id`, `region` | no | Only used by the Terraform provider as import defaults |

All values are strings; an account ID written as a JSON number is accepted. A
secret that lacks a required key is rejected with an error that names it. The
provider authenticates on first use and reuses one client per distinct
credentials for up to 6 hours, then authenticates again: the upstream clients
never renew a Keystone token, which expires after about 24 hours.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: selectel-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "auth_url": "https://cloud.api.selcloud.ru/identity/v3/",
      "auth_region": "ru-9",
      "domain_name": "123456",
      "username": "crossplane",
      "password": "<service user password>"
    }
---
apiVersion: selectel.m.crossplane.io/v1beta1
kind: ClusterProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: selectel-creds
      namespace: crossplane-system
      key: credentials
```

Then create managed resources, e.g.:

```yaml
apiVersion: selectel.m.crossplane.io/v1alpha1
kind: VPCProject
metadata:
  name: example
  namespace: default
spec:
  forProvider:
    name: example
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
---
apiVersion: selectel.m.crossplane.io/v1alpha1
kind: VPCNetwork
metadata:
  name: example
  namespace: default
spec:
  forProvider:
    name: example
    region: ru-9
    projectIdRef:
      name: example
  providerConfigRef:
    kind: ClusterProviderConfig
    name: default
```

Sensitive arguments, such as the password of a service user or a datastore, or
the value of a Secrets Manager secret, are read from Kubernetes secrets
(`passwordSecretRef`, `valueSecretRef`, ...). Sensitive attributes the API
returns, such as the token of a `ContainerRegistryToken` or the keys of
`IAMS3Credentials`, are published as connection details
(`spec.writeConnectionSecretToRef`). ID arguments can be set directly or
resolved from other managed resources with `*Ref` / `*Selector` fields. See
[`examples/`](examples/) and [`examples-generated/`](examples-generated/) for
more.

Two values are not kept out of the managed resources and are visible to
everyone who may read them:

- `userData` of `MKSNodeGroup` and `DedicatedServer` is a plain argument, in
  `spec` and in `status.atProvider`. Do not put tokens or passwords into it.
- The access key of `IAMS3Credentials` is the external name of the resource,
  so it shows in the `crossplane.io/external-name` annotation and in
  `status.atProvider.id`. The secret key is only published as a connection
  detail.

## Resource coverage

All kinds live in the `selectel.crossplane.io` group (cluster-scoped, legacy)
and `selectel.m.crossplane.io` (namespaced, Crossplane v2 style). The kind
drops the API version of the Terraform resource name.

The external name (`crossplane.io/external-name`) of every kind is the
Terraform ID given in the last column. Selectel assigns identifiers
server-side, so an object is created first and its ID is recorded afterwards;
to adopt an existing object, set the annotation to its ID and give the
arguments that locate it (`projectId`, `region`, the parent IDs).

| Kind | Terraform resource | Served by | External name (Terraform ID) |
| --- | --- | --- | --- |
| `VPCProject` | `selectel_vpc_project_v2` | SDKv2 | project ID (hex) |
| `VPCKeypair` | `selectel_vpc_keypair_v2` | SDKv2 | `<user_id>/<name>` (derived, adopts an existing key pair) |
| `VPCLicense` | `selectel_vpc_license_v2` | SDKv2 | numeric license ID |
| `VPCFloatingIP` | `selectel_vpc_floatingip_v2` | SDKv2 | floating IP UUID |
| `VPCPublicSubnet` | `selectel_vpc_public_subnet_v2` | SDKv2 | numeric subnet ID |
| `VPCPublicPort` | `selectel_vpc_public_port_v1` | SDKv2 | port UUID |
| `VPCNetwork` | `selectel_vpc_network_v2` | SDKv2 | network UUID |
| `VPCNetworkSubnet` | `selectel_vpc_network_subnet_v2` | SDKv2 | subnet UUID |
| `VPCNetworkSubnetRoute` | `selectel_vpc_network_subnet_route_v2` | SDKv2 | `<subnet_id>-route-<destination_cidr>-<next_hop>` |
| `VPCPort` | `selectel_vpc_port_v2` | SDKv2 | port UUID |
| `VPCPortForwarding` | `selectel_vpc_port_forwarding_v2` | SDKv2 | port forwarding rule UUID |
| `VPCPortSecurityGroupAssociation` | `selectel_vpc_port_secgroup_associate_v2` | SDKv2 | port UUID |
| `VPCFloatingIPAssociation` | `selectel_vpc_floatingip_associate_v2` | SDKv2 | floating IP UUID |
| `VPCRouter` | `selectel_vpc_router_v2` | SDKv2 | router UUID |
| `VPCRouterInterface` | `selectel_vpc_router_interface_v2` | SDKv2 | UUID of the router port |
| `VPCRouterRoute` | `selectel_vpc_router_route_v2` | SDKv2 | `<router_id>-route-<destination_cidr>-<next_hop>` |
| `VPCRouterRoutes` | `selectel_vpc_router_routes_v2` | SDKv2 | router UUID |
| `VPCRBACPolicy` | `selectel_vpc_rbac_policy_v2` | SDKv2 | RBAC policy UUID |
| `VPCSecurityGroup` | `selectel_vpc_secgroup_v2` | SDKv2 | security group UUID |
| `VPCSecurityGroupRule` | `selectel_vpc_secgroup_rule_v2` | SDKv2 | rule UUID |
| `ComputeVolume` | `selectel_compute_volume_v3` | Framework | volume UUID |
| `ComputeImage` | `selectel_compute_image_v2` | Framework | image UUID |
| `ComputeImageAccess` | `selectel_compute_image_access_v2` | Framework | `<image_id>/<member_id>` |
| `ComputeImageAccessAccept` | `selectel_compute_image_access_accept_v2` | Framework | `<image_id>/<member_id>` |
| `FileStorageShare` | `selectel_filestorage_share_v2` | Framework | share UUID |
| `FileStorageShareAccess` | `selectel_filestorage_share_access_v2` | Framework | access rule UUID |
| `IAMUser` | `selectel_iam_user_v1` | SDKv2 | user ID |
| `IAMServiceUser` | `selectel_iam_serviceuser_v1` | SDKv2 | service user ID |
| `IAMGroup` | `selectel_iam_group_v1` | SDKv2 | group ID |
| `IAMGroupMembership` | `selectel_iam_group_membership_v1` | SDKv2 | group ID |
| `IAMS3Credentials` | `selectel_iam_s3_credentials_v1` | SDKv2 | access key |
| `IAMSAMLFederation` | `selectel_iam_saml_federation_v1` | SDKv2 | federation ID |
| `IAMSAMLFederationCertificate` | `selectel_iam_saml_federation_certificate_v1` | SDKv2 | certificate ID |
| `IAMSAMLFederationGroupMappings` | `selectel_iam_saml_federation_group_mappings_v1` | SDKv2 | federation ID |
| `IAMOIDCFederation` | `selectel_iam_oidc_federation_v1` | SDKv2 | federation ID |
| `IAMOIDCFederationGroupMappings` | `selectel_iam_oidc_federation_group_mappings_v1` | SDKv2 | federation ID |
| `MKSCluster` | `selectel_mks_cluster_v1` | SDKv2 | cluster UUID |
| `MKSNodeGroup` | `selectel_mks_nodegroup_v1` | SDKv2 | `<cluster_id>/<nodegroup_id>` |
| `DNSZone` | `selectel_domains_zone_v2` | SDKv2 | zone UUID |
| `DNSRRSet` | `selectel_domains_rrset_v2` | SDKv2 | RRSet UUID |
| `DBaaSPostgreSQLDatastore` | `selectel_dbaas_postgresql_datastore_v1` | SDKv2 | datastore UUID |
| `DBaaSPostgreSQLDatabase` | `selectel_dbaas_postgresql_database_v1` | SDKv2 | database UUID |
| `DBaaSPostgreSQLExtension` | `selectel_dbaas_postgresql_extension_v1` | SDKv2 | extension UUID |
| `DBaaSPostgreSQLLogicalReplicationSlot` | `selectel_dbaas_postgresql_logical_replication_slot_v1` | SDKv2 | slot UUID |
| `DBaaSMySQLDatastore` | `selectel_dbaas_mysql_datastore_v1` | SDKv2 | datastore UUID |
| `DBaaSMySQLDatabase` | `selectel_dbaas_mysql_database_v1` | SDKv2 | database UUID |
| `DBaaSRedisDatastore` | `selectel_dbaas_redis_datastore_v1` | SDKv2 | datastore UUID |
| `DBaaSKafkaDatastore` | `selectel_dbaas_kafka_datastore_v1` | SDKv2 | datastore UUID |
| `DBaaSKafkaTopic` | `selectel_dbaas_kafka_topic_v1` | SDKv2 | topic UUID |
| `DBaaSKafkaACL` | `selectel_dbaas_kafka_acl_v1` | SDKv2 | ACL UUID |
| `DBaaSClickHouseDatastore` | `selectel_dbaas_clickhouse_datastore_v2` | SDKv2 | datastore UUID |
| `DBaaSClickHouseShardGroup` | `selectel_dbaas_clickhouse_shard_group_v2` | SDKv2 | shard group UUID |
| `DBaaSOpenSearchDatastore` | `selectel_dbaas_opensearch_datastore_v2` | SDKv2 | datastore UUID |
| `DBaaSUser` | `selectel_dbaas_user_v1` | SDKv2 | user UUID |
| `DBaaSGrant` | `selectel_dbaas_grant_v1` | SDKv2 | grant UUID |
| `DBaaSFirewall` | `selectel_dbaas_firewall_v1` | SDKv2 | checksum of the datastore ID and the addresses |
| `DBaaSPrometheusMetricToken` | `selectel_dbaas_prometheus_metric_token_v1` | SDKv2 | token UUID |
| `ContainerRegistry` | `selectel_craas_registry_v1` | SDKv2 | registry UUID |
| `ContainerRegistryToken` | `selectel_craas_token_v2` | SDKv2 | token UUID |
| `SecretsManagerSecret` | `selectel_secretsmanager_secret_v1` | SDKv2 | `<project_id>/<key>` |
| `SecretsManagerCertificate` | `selectel_secretsmanager_certificate_v1` | SDKv2 | certificate UUID |
| `DedicatedServer` | `selectel_dedicated_server_v1` | SDKv2 | server UUID |
| `DedicatedSSHKey` | `selectel_dedicated_ssh_keys_v1` | SDKv2 | SSH key ID |
| `DedicatedPrivateSubnet` | `selectel_dedicated_private_subnet_v1` | SDKv2 | subnet UUID |
| `CloudBackupPlan` | `selectel_cloudbackup_plan_v2` | SDKv2 | plan UUID |
| `GlobalRouter` | `selectel_global_router_router_v1` | SDKv2 | router UUID |
| `GlobalRouterVPCNetwork` | `selectel_global_router_vpc_network_v1` | SDKv2 | global router network UUID |
| `GlobalRouterVPCSubnet` | `selectel_global_router_vpc_subnet_v1` | SDKv2 | global router subnet UUID |
| `GlobalRouterDedicatedNetwork` | `selectel_global_router_dedicated_network_v1` | SDKv2 | global router network UUID |
| `GlobalRouterDedicatedSubnet` | `selectel_global_router_dedicated_subnet_v1` | SDKv2 | global router subnet UUID |
| `GlobalRouterStaticRoute` | `selectel_global_router_static_route_v1` | SDKv2 | static route UUID |
| `PrivateDNSService` | `selectel_private_dns_service_v1` | SDKv2 | service UUID |
| `PrivateDNSZone` | `selectel_private_dns_zone_v1` | SDKv2 | zone UUID |

"Served by" is the half of the upstream provider that implements the resource:
the Terraform Plugin SDKv2 provider (67 kinds) or the Terraform Plugin
Framework provider (6 kinds). It only matters for troubleshooting; both are
reconciled the same way.

### Not generated

These resources of the Terraform provider are deprecated upstream and replaced
by another resource, which is generated:

| Terraform resource | Reason |
| --- | --- |
| `selectel_vpc_subnet_v2` | deprecated, replaced by `selectel_vpc_public_subnet_v2` (`VPCPublicSubnet`) |
| `selectel_domains_domain_v1` | deprecated, replaced by `selectel_domains_zone_v2` (`DNSZone`) |
| `selectel_domains_record_v1` | deprecated, replaced by `selectel_domains_rrset_v2` (`DNSRRSet`) |
| `selectel_dbaas_datastore_v1` | deprecated, replaced by the per-engine datastores (`DBaaSPostgreSQLDatastore`, `DBaaSMySQLDatastore`, `DBaaSRedisDatastore`, ...) |
| `selectel_dbaas_database_v1` | deprecated, replaced by the per-engine databases (`DBaaSPostgreSQLDatabase`, `DBaaSMySQLDatabase`) |
| `selectel_dbaas_extension_v1` | deprecated, replaced by `selectel_dbaas_postgresql_extension_v1` (`DBaaSPostgreSQLExtension`) |
| `selectel_craas_token_v1` | deprecated, replaced by `selectel_craas_token_v2` (`ContainerRegistryToken`) |

Data sources are not managed resources and are not generated either. IDs that
Terraform configurations take from data sources (`typeId` and `flavorId` of a
datastore, `kubeVersion` of a cluster, `locationId`, `osId` and
`configurationId` of a dedicated server, `zoneId` of a global router network)
are set as plain values. The kubeconfig of an `MKSCluster` is a data source
upstream as well, so it is not published as a connection secret.

### References

`projectId` (including `targetProjectId`, `memberId` of an image access and
`role[].projectId` of IAM kinds) resolves from a `VPCProject`. The other ID
arguments resolve from the kind they name where that is unambiguous:

- networking: `networkId` → `VPCNetwork`, `subnetId` and `fixedIp[].subnetId` →
  `VPCNetworkSubnet`, `routerId` → `VPCRouter`, `portId` and `internalPortId` →
  `VPCPort`, `floatingipId` → `VPCFloatingIP`, `securityGroupId(s)` and
  `remoteGroupId` → `VPCSecurityGroup`;
- cloud servers: `imageId` → `ComputeImage`, `sourceVolumeId` →
  `ComputeVolume`, `shareId` → `FileStorageShare`;
- IAM: `groupId` and `groupMapping[].internalGroupId` → `IAMGroup`,
  `federationId` → `IAMSAMLFederation` or `IAMOIDCFederation`, `userId` of
  `IAMS3Credentials` and `VPCKeypair` → `IAMServiceUser`;
- managed databases: `datastoreId` and `databaseId` of the engine-specific
  kinds → the datastore and database of that engine, `userId` and `ownerId` →
  `DBaaSUser`;
- `clusterId` → `MKSCluster`, `zoneId` of `DNSRRSet` → `DNSZone`,
  `registryIds` → `ContainerRegistry`, `privateSubnetId` of `DedicatedServer` →
  `DedicatedPrivateSubnet`;
- global router: `routerId` → `GlobalRouter`, `networkId` →
  `GlobalRouterVPCNetwork` or `GlobalRouterDedicatedNetwork`, `osNetworkId` →
  `VPCNetwork`, `osSubnetId` → `VPCNetworkSubnet`.

Arguments whose target is ambiguous stay plain IDs: `datastoreId` (and
`databaseId`) of `DBaaSUser`, `DBaaSGrant` and `DBaaSFirewall`, which apply to
any engine; `subnetId` of the datastores, which is a private subnet or the
`subnetId` attribute of a `VPCPublicSubnet`; `userIds` of
`IAMGroupMembership`, which mixes users and service users; and `objectId` of
`VPCRBACPolicy`, a network or a security group.

### Notes

- The provider has been verified offline only (unit tests, CRD installation
  and reconciliation up to the authentication call against a local cluster); it
  has not been run against the Selectel API yet.
- Changing an argument that Terraform can only change by replacing the object
  (`region`, `projectId`, `cidr`, ...) is refused with an error instead of
  deleting and recreating the object.
- Several upstream resources (global router, DBaaS, IAM and others) report an
  object that does not exist as an error instead of "not found", which would
  leave the managed resource in error and block its deletion. The provider
  recognises the 404 messages of the global router, DBaaS, IAM, DNS and private
  DNS API clients and treats them as "not found" (`config/notfound.go`). A
  missing object of another API whose message is not recognised still shows the
  error until the managed resource is deleted with `deletionPolicy: Orphan` or its
  external name is cleared.
- Do not manage the routes of one router with both `VPCRouterRoute` and
  `VPCRouterRoutes`; `IAMGroupMembership`, the federation group mappings,
  `VPCRouterRoutes` and `DBaaSFirewall` own the complete list of the object
  they attach to.
- `ComputeImage` takes the data of an image from `imageSourceUrl`. The
  `local_file_path` argument of the Terraform resource is not available: it is
  a path on the provider's own filesystem, so it would let anyone who may
  create a `ComputeImage` read the files of the provider's pod.
- Datastores, clusters and dedicated servers take up to an hour to create; all
  kinds are reconciled asynchronously, with the timeouts of the Terraform
  provider.
- If the provider restarts before the ID of a new object is recorded, the
  managed resource stops with `cannot determine creation result` instead of
  creating the object again (`config/createguard.go`). Look for the object in
  Selectel: if it exists, set the `crossplane.io/external-name` annotation to
  its ID; if it does not, remove the `crossplane.io/external-create-succeeded`
  and `crossplane.io/external-create-pending` annotations. This also holds for
  a creation that had failed when the provider restarted.

## Development

```bash
make submodules   # initialize the build submodule
make generate     # regenerate APIs/controllers from the Terraform schema
make build        # build binaries and packages
make run          # run the controller out-of-cluster against $KUBECONFIG
```

The Terraform provider runs embedded in the controller (upjet no-fork mode), so
no Terraform CLI is involved at runtime. Upstream serves two providers behind a
[terraform-plugin-mux](https://github.com/hashicorp/terraform-plugin-mux)
server, and upjet reconciles each kind of resource through its own client:

- the SDKv2 provider is public upstream (`selectel.Provider`) and is used as
  is;
- the Plugin Framework provider is not exported (only the muxed server is), so
  [`internal/tfprovider`](internal/tfprovider) rebuilds it from the public
  resource constructors. Like upstream, it hands the client of the configured
  SDKv2 provider to the Framework resources. It also makes a state without an
  `id` read as "does not exist", because upjet observes a resource before
  creating it, which Terraform never does.

A resource added upstream to the Framework half must be added to
`internal/tfprovider`, and every new resource to `config/external_name.go` and
`config/groups.go`; `go test ./config/...` fails until then.

The upstream module is named `github.com/terraform-providers/terraform-provider-selectel`
and has no `/v9` suffix, so `go.mod` requires it by pseudo-version and replaces
it with `github.com/selectel/terraform-provider-selectel` at the commit of the
release. To upgrade the Terraform provider, bump `TERRAFORM_PROVIDER_VERSION`
in the `Makefile`, point both `go.mod` lines at the commit of that tag
(`go mod edit -replace github.com/terraform-providers/terraform-provider-selectel=github.com/selectel/terraform-provider-selectel@<commit>`,
then `go mod tidy` and copy the resolved pseudo-version to the `require` line)
and run `make generate`.

## Releasing

Push a `v*` tag; the [`publish`](.github/workflows/publish.yml) workflow builds
the multi-arch package, pushes it to
`ghcr.io/stasian/crossplane-provider-selectel` (and to
`xpkg.upbound.io/stasian` when the `XPKG_ACCESS_ID` / `XPKG_TOKEN` secrets are
set) and creates the GitHub release.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/STASiAN/crossplane-provider-selectel/issues).

## Licensing

crossplane-provider-selectel is under the Apache 2.0 license. The embedded
Selectel Terraform provider is under the Mozilla Public License 2.0.
