// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package qumulofilesystem

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type QumuloFileSystemConfig struct {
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
	// The initial administrator password of the Azure Native Qumulo Scalable File System.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#admin_password QumuloFileSystem#admin_password}
	AdminPassword *string `field:"required" json:"adminPassword" yaml:"adminPassword"`
	// The email address used for the Azure Native Qumulo Scalable File System.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#email QumuloFileSystem#email}
	Email *string `field:"required" json:"email" yaml:"email"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#location QumuloFileSystem#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of this Azure Native Qumulo Scalable File System resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#name QumuloFileSystem#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#resource_group_name QumuloFileSystem#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The storage SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#storage_sku QumuloFileSystem#storage_sku}
	StorageSku *string `field:"required" json:"storageSku" yaml:"storageSku"`
	// The delegated subnet ID for VNet injection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#subnet_id QumuloFileSystem#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// The availability zone to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#zone QumuloFileSystem#zone}
	Zone *string `field:"required" json:"zone" yaml:"zone"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#id QumuloFileSystem#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The marketplace offer ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#offer_id QumuloFileSystem#offer_id}
	OfferId *string `field:"optional" json:"offerId" yaml:"offerId"`
	// The marketplace plan ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#plan_id QumuloFileSystem#plan_id}
	PlanId *string `field:"optional" json:"planId" yaml:"planId"`
	// The marketplace publisher ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#publisher_id QumuloFileSystem#publisher_id}
	PublisherId *string `field:"optional" json:"publisherId" yaml:"publisherId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#tags QumuloFileSystem#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/qumulo_file_system#timeouts QumuloFileSystem#timeouts}
	Timeouts *QumuloFileSystemTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

