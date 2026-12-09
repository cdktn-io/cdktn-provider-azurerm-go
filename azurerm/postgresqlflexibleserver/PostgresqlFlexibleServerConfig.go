// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package postgresqlflexibleserver

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PostgresqlFlexibleServerConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#location PostgresqlFlexibleServer#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#name PostgresqlFlexibleServer#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#resource_group_name PostgresqlFlexibleServer#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The Administrator login for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#administrator_login PostgresqlFlexibleServer#administrator_login}
	AdministratorLogin *string `field:"optional" json:"administratorLogin" yaml:"administratorLogin"`
	// The Password associated with the `administrator_login` for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#administrator_password PostgresqlFlexibleServer#administrator_password}
	AdministratorPassword *string `field:"optional" json:"administratorPassword" yaml:"administratorPassword"`
	// The Password associated with the `administrator_login` for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#administrator_password_wo PostgresqlFlexibleServer#administrator_password_wo}
	AdministratorPasswordWo *string `field:"optional" json:"administratorPasswordWo" yaml:"administratorPasswordWo"`
	// An integer value used to trigger an update for `administrator_password_wo`. This property should be incremented when updating `administrator_password_wo`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#administrator_password_wo_version PostgresqlFlexibleServer#administrator_password_wo_version}
	AdministratorPasswordWoVersion *float64 `field:"optional" json:"administratorPasswordWoVersion" yaml:"administratorPasswordWoVersion"`
	// authentication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#authentication PostgresqlFlexibleServer#authentication}
	Authentication *PostgresqlFlexibleServerAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
	// Whether the storage auto grow for PostgreSQL Flexible Server is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#auto_grow_enabled PostgresqlFlexibleServer#auto_grow_enabled}
	AutoGrowEnabled interface{} `field:"optional" json:"autoGrowEnabled" yaml:"autoGrowEnabled"`
	// The backup retention days for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#backup_retention_days PostgresqlFlexibleServer#backup_retention_days}
	BackupRetentionDays *float64 `field:"optional" json:"backupRetentionDays" yaml:"backupRetentionDays"`
	// cluster block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#cluster PostgresqlFlexibleServer#cluster}
	Cluster *PostgresqlFlexibleServerCluster `field:"optional" json:"cluster" yaml:"cluster"`
	// The creation mode which can be used to restore or replicate existing servers.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#create_mode PostgresqlFlexibleServer#create_mode}
	CreateMode *string `field:"optional" json:"createMode" yaml:"createMode"`
	// customer_managed_key block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#customer_managed_key PostgresqlFlexibleServer#customer_managed_key}
	CustomerManagedKey *PostgresqlFlexibleServerCustomerManagedKey `field:"optional" json:"customerManagedKey" yaml:"customerManagedKey"`
	// The ID of the Virtual Network subnet to create the PostgreSQL Flexible Server.
	//
	// The provided subnet should not have any other resource deployed in it and this subnet will be delegated to the PostgreSQL Flexible Server, if not already delegated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#delegated_subnet_id PostgresqlFlexibleServer#delegated_subnet_id}
	DelegatedSubnetId *string `field:"optional" json:"delegatedSubnetId" yaml:"delegatedSubnetId"`
	// Whether Geo-Redundant backup is enabled on the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#geo_redundant_backup_enabled PostgresqlFlexibleServer#geo_redundant_backup_enabled}
	GeoRedundantBackupEnabled interface{} `field:"optional" json:"geoRedundantBackupEnabled" yaml:"geoRedundantBackupEnabled"`
	// high_availability block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#high_availability PostgresqlFlexibleServer#high_availability}
	HighAvailability *PostgresqlFlexibleServerHighAvailability `field:"optional" json:"highAvailability" yaml:"highAvailability"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#id PostgresqlFlexibleServer#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#identity PostgresqlFlexibleServer#identity}
	Identity *PostgresqlFlexibleServerIdentity `field:"optional" json:"identity" yaml:"identity"`
	// maintenance_window block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#maintenance_window PostgresqlFlexibleServer#maintenance_window}
	MaintenanceWindow *PostgresqlFlexibleServerMaintenanceWindow `field:"optional" json:"maintenanceWindow" yaml:"maintenanceWindow"`
	// The point in time to restore from `source_server_id` when `create_mode` is `GeoRestore`, `PointInTimeRestore`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#point_in_time_restore_time_in_utc PostgresqlFlexibleServer#point_in_time_restore_time_in_utc}
	PointInTimeRestoreTimeInUtc *string `field:"optional" json:"pointInTimeRestoreTimeInUtc" yaml:"pointInTimeRestoreTimeInUtc"`
	// The ID of the private DNS zone to create the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#private_dns_zone_id PostgresqlFlexibleServer#private_dns_zone_id}
	PrivateDnsZoneId *string `field:"optional" json:"privateDnsZoneId" yaml:"privateDnsZoneId"`
	// Whether this PostgreSQL Flexible Server is publicly accessible.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#public_network_access_enabled PostgresqlFlexibleServer#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// The replication role for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#replication_role PostgresqlFlexibleServer#replication_role}
	ReplicationRole *string `field:"optional" json:"replicationRole" yaml:"replicationRole"`
	// The SKU Name for the PostgreSQL Flexible Server.
	//
	// The name of the SKU, follows the `tier` + `name` pattern (e.g. `B_Standard_B1ms`, `B_Standard_B2ats_v2`, `GP_Standard_D2s_v3`, `MO_Standard_E4s_v3`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#sku_name PostgresqlFlexibleServer#sku_name}
	SkuName *string `field:"optional" json:"skuName" yaml:"skuName"`
	// The resource ID of the source PostgreSQL Flexible Server to be restored.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#source_server_id PostgresqlFlexibleServer#source_server_id}
	SourceServerId *string `field:"optional" json:"sourceServerId" yaml:"sourceServerId"`
	// The maximum IOPS supported for storage.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#storage_iops PostgresqlFlexibleServer#storage_iops}
	StorageIops *float64 `field:"optional" json:"storageIops" yaml:"storageIops"`
	// The max storage allowed for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#storage_mb PostgresqlFlexibleServer#storage_mb}
	StorageMb *float64 `field:"optional" json:"storageMb" yaml:"storageMb"`
	// The maximum throughput supported for storage in MB/s.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#storage_throughput PostgresqlFlexibleServer#storage_throughput}
	StorageThroughput *float64 `field:"optional" json:"storageThroughput" yaml:"storageThroughput"`
	// The name of storage performance tier for IOPS of the PostgreSQL Flexible Server.
	//
	// See the `storage_tier` defaults based on `storage_mb` table below.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#storage_tier PostgresqlFlexibleServer#storage_tier}
	StorageTier *string `field:"optional" json:"storageTier" yaml:"storageTier"`
	// The type of storage used for the PostgreSQL Flexible Server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#storage_type PostgresqlFlexibleServer#storage_type}
	StorageType *string `field:"optional" json:"storageType" yaml:"storageType"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#tags PostgresqlFlexibleServer#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#timeouts PostgresqlFlexibleServer#timeouts}
	Timeouts *PostgresqlFlexibleServerTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The version of PostgreSQL Flexible Server to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#version PostgresqlFlexibleServer#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
	// The availability zone to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/postgresql_flexible_server#zone PostgresqlFlexibleServer#zone}
	Zone *string `field:"optional" json:"zone" yaml:"zone"`
}

