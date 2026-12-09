// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagecontainerimmutabilitypolicy

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StorageContainerImmutabilityPolicyConfig struct {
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
	// The time interval in days that the data needs to be kept in a non-erasable and non-modifiable state.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#immutability_period_in_days StorageContainerImmutabilityPolicy#immutability_period_in_days}
	ImmutabilityPeriodInDays *float64 `field:"required" json:"immutabilityPeriodInDays" yaml:"immutabilityPeriodInDays"`
	// The Resource Manager ID of the Storage Container where this Immutability Policy should be applied.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#storage_container_resource_manager_id StorageContainerImmutabilityPolicy#storage_container_resource_manager_id}
	StorageContainerResourceManagerId *string `field:"required" json:"storageContainerResourceManagerId" yaml:"storageContainerResourceManagerId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#id StorageContainerImmutabilityPolicy#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Whether to lock this immutability policy. Cannot be set to `false` once the policy has been locked.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#locked StorageContainerImmutabilityPolicy#locked}
	Locked interface{} `field:"optional" json:"locked" yaml:"locked"`
	// Whether to allow protected append writes to block and append blobs to the container. Cannot be set with `protected_append_writes_enabled`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#protected_append_writes_all_enabled StorageContainerImmutabilityPolicy#protected_append_writes_all_enabled}
	ProtectedAppendWritesAllEnabled interface{} `field:"optional" json:"protectedAppendWritesAllEnabled" yaml:"protectedAppendWritesAllEnabled"`
	// Whether to allow protected append writes to append blobs to the container. Cannot be set with `protected_append_writes_all_enabled`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#protected_append_writes_enabled StorageContainerImmutabilityPolicy#protected_append_writes_enabled}
	ProtectedAppendWritesEnabled interface{} `field:"optional" json:"protectedAppendWritesEnabled" yaml:"protectedAppendWritesEnabled"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_container_immutability_policy#timeouts StorageContainerImmutabilityPolicy#timeouts}
	Timeouts *StorageContainerImmutabilityPolicyTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

