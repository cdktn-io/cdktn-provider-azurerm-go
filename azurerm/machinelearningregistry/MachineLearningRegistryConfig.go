// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package machinelearningregistry

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MachineLearningRegistryConfig struct {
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
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#identity MachineLearningRegistry#identity}
	Identity *MachineLearningRegistryIdentity `field:"required" json:"identity" yaml:"identity"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#location MachineLearningRegistry#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#name MachineLearningRegistry#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#resource_group_name MachineLearningRegistry#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#id MachineLearningRegistry#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#public_network_access MachineLearningRegistry#public_network_access}.
	PublicNetworkAccess *string `field:"optional" json:"publicNetworkAccess" yaml:"publicNetworkAccess"`
	// replication_region block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#replication_region MachineLearningRegistry#replication_region}
	ReplicationRegion interface{} `field:"optional" json:"replicationRegion" yaml:"replicationRegion"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#system_created_storage_account_hierarchical_namespace_enabled MachineLearningRegistry#system_created_storage_account_hierarchical_namespace_enabled}.
	SystemCreatedStorageAccountHierarchicalNamespaceEnabled interface{} `field:"optional" json:"systemCreatedStorageAccountHierarchicalNamespaceEnabled" yaml:"systemCreatedStorageAccountHierarchicalNamespaceEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#system_created_storage_account_type MachineLearningRegistry#system_created_storage_account_type}.
	SystemCreatedStorageAccountType *string `field:"optional" json:"systemCreatedStorageAccountType" yaml:"systemCreatedStorageAccountType"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#tags MachineLearningRegistry#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/machine_learning_registry#timeouts MachineLearningRegistry#timeouts}
	Timeouts *MachineLearningRegistryTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

