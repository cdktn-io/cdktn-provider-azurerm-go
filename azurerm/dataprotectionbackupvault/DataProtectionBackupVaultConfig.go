// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dataprotectionbackupvault

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataProtectionBackupVaultConfig struct {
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
	// The type of the data store.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#datastore_type DataProtectionBackupVault#datastore_type}
	DatastoreType *string `field:"required" json:"datastoreType" yaml:"datastoreType"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#location DataProtectionBackupVault#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Backup Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#name DataProtectionBackupVault#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The backup storage redundancy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#redundancy DataProtectionBackupVault#redundancy}
	Redundancy *string `field:"required" json:"redundancy" yaml:"redundancy"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#resource_group_name DataProtectionBackupVault#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#alerts_for_all_job_failures_enabled DataProtectionBackupVault#alerts_for_all_job_failures_enabled}.
	AlertsForAllJobFailuresEnabled interface{} `field:"optional" json:"alertsForAllJobFailuresEnabled" yaml:"alertsForAllJobFailuresEnabled"`
	// Whether to enable cross-region restore for the Backup Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#cross_region_restore_enabled DataProtectionBackupVault#cross_region_restore_enabled}
	CrossRegionRestoreEnabled interface{} `field:"optional" json:"crossRegionRestoreEnabled" yaml:"crossRegionRestoreEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#id DataProtectionBackupVault#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#identity DataProtectionBackupVault#identity}
	Identity *DataProtectionBackupVaultIdentity `field:"optional" json:"identity" yaml:"identity"`
	// The state of immutability for this Backup Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#immutability DataProtectionBackupVault#immutability}
	Immutability *string `field:"optional" json:"immutability" yaml:"immutability"`
	// The soft delete retention duration for this Backup Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#retention_duration_in_days DataProtectionBackupVault#retention_duration_in_days}
	RetentionDurationInDays *float64 `field:"optional" json:"retentionDurationInDays" yaml:"retentionDurationInDays"`
	// The state of soft delete for this Backup Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#soft_delete DataProtectionBackupVault#soft_delete}
	SoftDelete *string `field:"optional" json:"softDelete" yaml:"softDelete"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#tags DataProtectionBackupVault#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_protection_backup_vault#timeouts DataProtectionBackupVault#timeouts}
	Timeouts *DataProtectionBackupVaultTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

