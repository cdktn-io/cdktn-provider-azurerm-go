// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqldatabase

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MssqlDatabaseConfig struct {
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
	// The name of the MS SQL Database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#name MssqlDatabase#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the MS SQL Server on which to create the database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#server_id MssqlDatabase#server_id}
	ServerId *string `field:"required" json:"serverId" yaml:"serverId"`
	// Time in minutes after which database is automatically paused.
	//
	// A value of `-1` means that automatic pause is disabled. This property is only settable for Serverless databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#auto_pause_delay_in_minutes MssqlDatabase#auto_pause_delay_in_minutes}
	AutoPauseDelayInMinutes *float64 `field:"optional" json:"autoPauseDelayInMinutes" yaml:"autoPauseDelayInMinutes"`
	// The collation of the database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#collation MssqlDatabase#collation}
	Collation *string `field:"optional" json:"collation" yaml:"collation"`
	// The create mode of the database. Mutually exclusive with `import`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#create_mode MssqlDatabase#create_mode}
	CreateMode *string `field:"optional" json:"createMode" yaml:"createMode"`
	// The ID of the source database from which to create the new database.
	//
	// This should only be used for databases with `create_mode` values that use another database as reference.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#creation_source_database_id MssqlDatabase#creation_source_database_id}
	CreationSourceDatabaseId *string `field:"optional" json:"creationSourceDatabaseId" yaml:"creationSourceDatabaseId"`
	// The ID of the elastic pool containing this database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#elastic_pool_id MssqlDatabase#elastic_pool_id}
	ElasticPoolId *string `field:"optional" json:"elasticPoolId" yaml:"elasticPoolId"`
	// The type of enclave to be used by the elastic pool.
	//
	// When `enclave_type` is not specified (e.g., the default) enclaves are not enabled on the database. Once enabled (e.g., by specifying `Default` or `VBS`) removing the `enclave_type` field from the configuration file will force the creation of a new resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#enclave_type MssqlDatabase#enclave_type}
	EnclaveType *string `field:"optional" json:"enclaveType" yaml:"enclaveType"`
	// A boolean that specifies if the Geo Backup Policy is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#geo_backup_enabled MssqlDatabase#geo_backup_enabled}
	GeoBackupEnabled interface{} `field:"optional" json:"geoBackupEnabled" yaml:"geoBackupEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#id MssqlDatabase#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#identity MssqlDatabase#identity}
	Identity *MssqlDatabaseIdentity `field:"optional" json:"identity" yaml:"identity"`
	// import block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#import MssqlDatabase#import}
	Import *MssqlDatabaseImport `field:"optional" json:"import" yaml:"import"`
	// A boolean that specifies if this is a ledger database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#ledger_enabled MssqlDatabase#ledger_enabled}
	LedgerEnabled interface{} `field:"optional" json:"ledgerEnabled" yaml:"ledgerEnabled"`
	// The license type applied to this database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#license_type MssqlDatabase#license_type}
	LicenseType *string `field:"optional" json:"licenseType" yaml:"licenseType"`
	// long_term_retention_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#long_term_retention_policy MssqlDatabase#long_term_retention_policy}
	LongTermRetentionPolicy *MssqlDatabaseLongTermRetentionPolicy `field:"optional" json:"longTermRetentionPolicy" yaml:"longTermRetentionPolicy"`
	// The name of the Public Maintenance Configuration window to apply to the database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#maintenance_configuration_name MssqlDatabase#maintenance_configuration_name}
	MaintenanceConfigurationName *string `field:"optional" json:"maintenanceConfigurationName" yaml:"maintenanceConfigurationName"`
	// The max size of the database in gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#max_size_gb MssqlDatabase#max_size_gb}
	MaxSizeGb *float64 `field:"optional" json:"maxSizeGb" yaml:"maxSizeGb"`
	// Minimal capacity that database will always have allocated, if not paused. This property is only settable for Serverless databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#min_capacity MssqlDatabase#min_capacity}
	MinCapacity *float64 `field:"optional" json:"minCapacity" yaml:"minCapacity"`
	// The number of readonly secondary replicas associated with the database to which readonly application intent connections may be routed.
	//
	// This property is only settable for Hyperscale edition databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#read_replica_count MssqlDatabase#read_replica_count}
	ReadReplicaCount *float64 `field:"optional" json:"readReplicaCount" yaml:"readReplicaCount"`
	// If enabled, connections that have application intent set to readonly in their connection string may be routed to a readonly secondary replica.
	//
	// This property is only settable for Premium and Business Critical databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#read_scale MssqlDatabase#read_scale}
	ReadScale interface{} `field:"optional" json:"readScale" yaml:"readScale"`
	// The ID of the database to be recovered. This property is only applicable when the `create_mode` is `Recovery`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#recover_database_id MssqlDatabase#recover_database_id}
	RecoverDatabaseId *string `field:"optional" json:"recoverDatabaseId" yaml:"recoverDatabaseId"`
	// The ID of the Recovery Services Recovery Point ID to be restored.
	//
	// This property is only applicable when the `create_mode` is `Recovery`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#recovery_point_id MssqlDatabase#recovery_point_id}
	RecoveryPointId *string `field:"optional" json:"recoveryPointId" yaml:"recoveryPointId"`
	// The ID of the database to be restored. This property is only applicable when the `create_mode` is `Restore`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#restore_dropped_database_id MssqlDatabase#restore_dropped_database_id}
	RestoreDroppedDatabaseId *string `field:"optional" json:"restoreDroppedDatabaseId" yaml:"restoreDroppedDatabaseId"`
	// The ID of the long term retention backup to be restored.
	//
	// This property is only applicable when the `create_mode` is `RestoreLongTermRetentionBackup`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#restore_long_term_retention_backup_id MssqlDatabase#restore_long_term_retention_backup_id}
	RestoreLongTermRetentionBackupId *string `field:"optional" json:"restoreLongTermRetentionBackupId" yaml:"restoreLongTermRetentionBackupId"`
	// The point in time (ISO8601 format) of the source database that will be restored to create the new database.
	//
	// This property is only settable for `create_mode`= `PointInTimeRestore` databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#restore_point_in_time MssqlDatabase#restore_point_in_time}
	RestorePointInTime *string `field:"optional" json:"restorePointInTime" yaml:"restorePointInTime"`
	// The name of the sample schema to apply when creating this database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#sample_name MssqlDatabase#sample_name}
	SampleName *string `field:"optional" json:"sampleName" yaml:"sampleName"`
	// How the replica of this database is made.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#secondary_type MssqlDatabase#secondary_type}
	SecondaryType *string `field:"optional" json:"secondaryType" yaml:"secondaryType"`
	// short_term_retention_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#short_term_retention_policy MssqlDatabase#short_term_retention_policy}
	ShortTermRetentionPolicy *MssqlDatabaseShortTermRetentionPolicy `field:"optional" json:"shortTermRetentionPolicy" yaml:"shortTermRetentionPolicy"`
	// The name of the SKU used by the database.
	//
	// For example, `GP_S_Gen5_2`, `HS_Gen4_1`, `BC_Gen5_2`, `ElasticPool`, `Basic`, `S0`, `P2`, `DW100c`, `DS100`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#sku_name MssqlDatabase#sku_name}
	SkuName *string `field:"optional" json:"skuName" yaml:"skuName"`
	// The Storage Account type used to store backups for this database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#storage_account_type MssqlDatabase#storage_account_type}
	StorageAccountType *string `field:"optional" json:"storageAccountType" yaml:"storageAccountType"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#tags MssqlDatabase#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// threat_detection_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#threat_detection_policy MssqlDatabase#threat_detection_policy}
	ThreatDetectionPolicy *MssqlDatabaseThreatDetectionPolicy `field:"optional" json:"threatDetectionPolicy" yaml:"threatDetectionPolicy"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#timeouts MssqlDatabase#timeouts}
	Timeouts *MssqlDatabaseTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// If set to true, Transparent Data Encryption will be enabled on the database.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#transparent_data_encryption_enabled MssqlDatabase#transparent_data_encryption_enabled}
	TransparentDataEncryptionEnabled interface{} `field:"optional" json:"transparentDataEncryptionEnabled" yaml:"transparentDataEncryptionEnabled"`
	// Boolean flag to specify whether TDE automatically rotates the encryption Key to latest version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#transparent_data_encryption_key_automatic_rotation_enabled MssqlDatabase#transparent_data_encryption_key_automatic_rotation_enabled}
	TransparentDataEncryptionKeyAutomaticRotationEnabled interface{} `field:"optional" json:"transparentDataEncryptionKeyAutomaticRotationEnabled" yaml:"transparentDataEncryptionKeyAutomaticRotationEnabled"`
	// The fully versioned `Key Vault` `Key` URL (e.g. `'https://<YourVaultName>.vault.azure.net/keys/<YourKeyName>/<YourKeyVersion>`) to be used as the `Customer Managed Key` (CMK/BYOK) for the `Transparent Data Encryption` (TDE) layer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#transparent_data_encryption_key_vault_key_id MssqlDatabase#transparent_data_encryption_key_vault_key_id}
	TransparentDataEncryptionKeyVaultKeyId *string `field:"optional" json:"transparentDataEncryptionKeyVaultKeyId" yaml:"transparentDataEncryptionKeyVaultKeyId"`
	// Whether this database is zone redundant, which means the replicas of this database will be spread across multiple Availability Zones.
	//
	// This property is only settable for Premium and Business Critical databases.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_database#zone_redundant MssqlDatabase#zone_redundant}
	ZoneRedundant interface{} `field:"optional" json:"zoneRedundant" yaml:"zoneRedundant"`
}

