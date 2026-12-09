// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dataazurermstorageaccountsas

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataAzurermStorageAccountSasConfig struct {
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
	// The connection string for the Storage Account to which this SAS applies.
	//
	// Typically directly from the `primary_connection_string` attribute of a terraform created `azurerm_storage_account` resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#connection_string DataAzurermStorageAccountSas#connection_string}
	ConnectionString *string `field:"required" json:"connectionString" yaml:"connectionString"`
	// The expiration time and date of this SAS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#expiry DataAzurermStorageAccountSas#expiry}
	Expiry *string `field:"required" json:"expiry" yaml:"expiry"`
	// resource_types block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#resource_types DataAzurermStorageAccountSas#resource_types}
	ResourceTypes *DataAzurermStorageAccountSasResourceTypes `field:"required" json:"resourceTypes" yaml:"resourceTypes"`
	// services block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#services DataAzurermStorageAccountSas#services}
	Services *DataAzurermStorageAccountSasServices `field:"required" json:"services" yaml:"services"`
	// The starting time and date of validity of this SAS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#start DataAzurermStorageAccountSas#start}
	Start *string `field:"required" json:"start" yaml:"start"`
	// Only permit `https` access. If `false`, both `http` and `https` are permitted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#https_only DataAzurermStorageAccountSas#https_only}
	HttpsOnly interface{} `field:"optional" json:"httpsOnly" yaml:"httpsOnly"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#id DataAzurermStorageAccountSas#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// IP address, or a range of IP addresses, from which to accept requests.
	//
	// When specifying a range, the range is inclusive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#ip_addresses DataAzurermStorageAccountSas#ip_addresses}
	IpAddresses *string `field:"optional" json:"ipAddresses" yaml:"ipAddresses"`
	// permissions block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#permissions DataAzurermStorageAccountSas#permissions}
	Permissions *DataAzurermStorageAccountSasPermissions `field:"optional" json:"permissions" yaml:"permissions"`
	// The signed storage service version to use to authorize requests made with this account SAS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#signed_version DataAzurermStorageAccountSas#signed_version}
	SignedVersion *string `field:"optional" json:"signedVersion" yaml:"signedVersion"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/data-sources/storage_account_sas#timeouts DataAzurermStorageAccountSas#timeouts}
	Timeouts *DataAzurermStorageAccountSasTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

