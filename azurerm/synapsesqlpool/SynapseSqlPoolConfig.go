// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package synapsesqlpool

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SynapseSqlPoolConfig struct {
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
	// The name which should be used for this Synapse SQL Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#name SynapseSqlPool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The SKU Name for this Synapse SQL Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#sku_name SynapseSqlPool#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// The Storage Account type that will be used to store backups for this Synapse SQL Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#storage_account_type SynapseSqlPool#storage_account_type}
	StorageAccountType *string `field:"required" json:"storageAccountType" yaml:"storageAccountType"`
	// The ID of the Synapse Workspace within which this SQL Pool should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#synapse_workspace_id SynapseSqlPool#synapse_workspace_id}
	SynapseWorkspaceId *string `field:"required" json:"synapseWorkspaceId" yaml:"synapseWorkspaceId"`
	// The name of the collation to use with this pool, only applicable when `create_mode` is set to `Default`.
	//
	// Azure default is `SQL_LATIN1_GENERAL_CP1_CI_AS`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#collation SynapseSqlPool#collation}
	Collation *string `field:"optional" json:"collation" yaml:"collation"`
	// How to create the SQL Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#create_mode SynapseSqlPool#create_mode}
	CreateMode *string `field:"optional" json:"createMode" yaml:"createMode"`
	// Whether transparent data encryption is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#data_encrypted SynapseSqlPool#data_encrypted}
	DataEncrypted interface{} `field:"optional" json:"dataEncrypted" yaml:"dataEncrypted"`
	// Whether geo-backup policy is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#geo_backup_policy_enabled SynapseSqlPool#geo_backup_policy_enabled}
	GeoBackupPolicyEnabled interface{} `field:"optional" json:"geoBackupPolicyEnabled" yaml:"geoBackupPolicyEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#id SynapseSqlPool#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The ID of the Synapse SQL Pool or SQL Database which is to back up, only applicable when `create_mode` is set to `Recovery`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#recovery_database_id SynapseSqlPool#recovery_database_id}
	RecoveryDatabaseId *string `field:"optional" json:"recoveryDatabaseId" yaml:"recoveryDatabaseId"`
	// restore block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#restore SynapseSqlPool#restore}
	Restore *SynapseSqlPoolRestore `field:"optional" json:"restore" yaml:"restore"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#tags SynapseSqlPool#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/synapse_sql_pool#timeouts SynapseSqlPool#timeouts}
	Timeouts *SynapseSqlPoolTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

