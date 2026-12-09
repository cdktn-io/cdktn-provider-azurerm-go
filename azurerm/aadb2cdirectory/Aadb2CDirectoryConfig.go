// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aadb2cdirectory

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type Aadb2CDirectoryConfig struct {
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
	// Location in which the B2C tenant is hosted and data resides.
	//
	// The `data_residency_location` should be valid for the specified `country_code`. See [official docs](https://aka.ms/B2CDataResidency) for more information.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#data_residency_location Aadb2CDirectory#data_residency_location}
	DataResidencyLocation *string `field:"required" json:"dataResidencyLocation" yaml:"dataResidencyLocation"`
	// Domain name of the B2C tenant, including the `.onmicrosoft.com` suffix.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#domain_name Aadb2CDirectory#domain_name}
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#resource_group_name Aadb2CDirectory#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Billing SKU for the B2C tenant. See [official docs](https://aka.ms/b2cBilling) for more information.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#sku_name Aadb2CDirectory#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// Country code of the B2C tenant.
	//
	// The `country_code` should be valid for the specified `data_residency_location`. See [official docs](https://aka.ms/B2CDataResidency) for valid country codes. Required when creating a new resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#country_code Aadb2CDirectory#country_code}
	CountryCode *string `field:"optional" json:"countryCode" yaml:"countryCode"`
	// The initial display name of the B2C tenant.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#display_name Aadb2CDirectory#display_name}
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#id Aadb2CDirectory#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#tags Aadb2CDirectory#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/aadb2c_directory#timeouts Aadb2CDirectory#timeouts}
	Timeouts *Aadb2CDirectoryTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

