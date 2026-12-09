// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package extendedlocationcustomlocation

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ExtendedLocationCustomLocationConfig struct {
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
	// The list of Cluster Extension IDs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#cluster_extension_ids ExtendedLocationCustomLocation#cluster_extension_ids}
	ClusterExtensionIds *[]*string `field:"required" json:"clusterExtensionIds" yaml:"clusterExtensionIds"`
	// The host resource ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#host_resource_id ExtendedLocationCustomLocation#host_resource_id}
	HostResourceId *string `field:"required" json:"hostResourceId" yaml:"hostResourceId"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#location ExtendedLocationCustomLocation#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this Custom Location.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#name ExtendedLocationCustomLocation#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The namespace of the Custom Location.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#namespace ExtendedLocationCustomLocation#namespace}
	Namespace *string `field:"required" json:"namespace" yaml:"namespace"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#resource_group_name ExtendedLocationCustomLocation#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// authentication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#authentication ExtendedLocationCustomLocation#authentication}
	Authentication *ExtendedLocationCustomLocationAuthentication `field:"optional" json:"authentication" yaml:"authentication"`
	// The display name of the Custom Location.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#display_name ExtendedLocationCustomLocation#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The host type of the Custom Location.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#host_type ExtendedLocationCustomLocation#host_type}
	HostType *string `field:"optional" json:"hostType" yaml:"hostType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#id ExtendedLocationCustomLocation#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/extended_location_custom_location#timeouts ExtendedLocationCustomLocation#timeouts}
	Timeouts *ExtendedLocationCustomLocationTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

