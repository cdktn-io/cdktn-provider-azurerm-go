// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package customipprefix

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type CustomIpPrefixConfig struct {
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
	// The `cidr` of the Custom IP Prefix, either IPv4 or IPv6.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#cidr CustomIpPrefix#cidr}
	Cidr *string `field:"required" json:"cidr" yaml:"cidr"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#location CustomIpPrefix#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Custom IP Prefix.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#name CustomIpPrefix#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#resource_group_name CustomIpPrefix#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The custom IP prefix should be commissioned after provisioning in Azure.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#commissioning_enabled CustomIpPrefix#commissioning_enabled}
	CommissioningEnabled interface{} `field:"optional" json:"commissioningEnabled" yaml:"commissioningEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#id CustomIpPrefix#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The custom IP prefix should not be publicly advertised on the Internet when commissioned (regional commissioning feature).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#internet_advertising_disabled CustomIpPrefix#internet_advertising_disabled}
	InternetAdvertisingDisabled interface{} `field:"optional" json:"internetAdvertisingDisabled" yaml:"internetAdvertisingDisabled"`
	// The ID of the parent prefix. Only needed when creating a regional/child IPv6 prefix.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#parent_custom_ip_prefix_id CustomIpPrefix#parent_custom_ip_prefix_id}
	ParentCustomIpPrefixId *string `field:"optional" json:"parentCustomIpPrefixId" yaml:"parentCustomIpPrefixId"`
	// The expiration date of the Route Origin Authorization (ROA) document which has been filed with the Routing Internet Registry (RIR) for this prefix.
	//
	// The expected format is `YYYY-MM-DD`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#roa_validity_end_date CustomIpPrefix#roa_validity_end_date}
	RoaValidityEndDate *string `field:"optional" json:"roaValidityEndDate" yaml:"roaValidityEndDate"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#tags CustomIpPrefix#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#timeouts CustomIpPrefix#timeouts}
	Timeouts *CustomIpPrefixTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The signed base64-encoded authorization message, which will be sent to Microsoft for WAN verification.
	//
	// Refer to [Azure documentation](https://learn.microsoft.com/azure/virtual-network/ip-services/create-custom-ip-address-prefix-cli#certificate-readiness) for more details about the process for your RIR.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#wan_validation_signed_message CustomIpPrefix#wan_validation_signed_message}
	WanValidationSignedMessage *string `field:"optional" json:"wanValidationSignedMessage" yaml:"wanValidationSignedMessage"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/custom_ip_prefix#zones CustomIpPrefix#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

