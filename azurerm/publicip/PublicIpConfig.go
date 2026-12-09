// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package publicip

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PublicIpConfig struct {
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
	// The allocation method for this IP address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#allocation_method PublicIp#allocation_method}
	AllocationMethod *string `field:"required" json:"allocationMethod" yaml:"allocationMethod"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#location PublicIp#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Public IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#name PublicIp#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#resource_group_name PublicIp#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The DDoS protection mode of the public IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#ddos_protection_mode PublicIp#ddos_protection_mode}
	DdosProtectionMode *string `field:"optional" json:"ddosProtectionMode" yaml:"ddosProtectionMode"`
	// The ID of DDoS protection plan associated with the public IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#ddos_protection_plan_id PublicIp#ddos_protection_plan_id}
	DdosProtectionPlanId *string `field:"optional" json:"ddosProtectionPlanId" yaml:"ddosProtectionPlanId"`
	// Label for the Domain Name.
	//
	// Will be used to make up the FQDN. If a domain name label is specified, an A DNS record is created for the public IP in the Microsoft Azure DNS system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#domain_name_label PublicIp#domain_name_label}
	DomainNameLabel *string `field:"optional" json:"domainNameLabel" yaml:"domainNameLabel"`
	// Scope for the domain name label.
	//
	// If a domain name label scope is specified, an A DNS record is created for the public IP in the Microsoft Azure DNS system with a hashed value includes in FQDN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#domain_name_label_scope PublicIp#domain_name_label_scope}
	DomainNameLabelScope *string `field:"optional" json:"domainNameLabelScope" yaml:"domainNameLabelScope"`
	// The Edge Zone within the Azure Region to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#edge_zone PublicIp#edge_zone}
	EdgeZone *string `field:"optional" json:"edgeZone" yaml:"edgeZone"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#id PublicIp#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The timeout for the TCP idle connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#idle_timeout_in_minutes PublicIp#idle_timeout_in_minutes}
	IdleTimeoutInMinutes *float64 `field:"optional" json:"idleTimeoutInMinutes" yaml:"idleTimeoutInMinutes"`
	// A mapping of IP tags to assign to the public IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#ip_tags PublicIp#ip_tags}
	IpTags *map[string]*string `field:"optional" json:"ipTags" yaml:"ipTags"`
	// The IP Version to use, IPv6 or IPv4.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#ip_version PublicIp#ip_version}
	IpVersion *string `field:"optional" json:"ipVersion" yaml:"ipVersion"`
	// If specified then public IP address allocated will be provided from the public IP prefix resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#public_ip_prefix_id PublicIp#public_ip_prefix_id}
	PublicIpPrefixId *string `field:"optional" json:"publicIpPrefixId" yaml:"publicIpPrefixId"`
	// A fully qualified domain name that resolves to this public IP address.
	//
	// If the reverseFqdn is specified, then a PTR DNS record is created pointing from the IP address in the in-addr.arpa domain to the reverse FQDN.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#reverse_fqdn PublicIp#reverse_fqdn}
	ReverseFqdn *string `field:"optional" json:"reverseFqdn" yaml:"reverseFqdn"`
	// The SKU of the Public IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#sku PublicIp#sku}
	Sku *string `field:"optional" json:"sku" yaml:"sku"`
	// The SKU Tier that should be used for the Public IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#sku_tier PublicIp#sku_tier}
	SkuTier *string `field:"optional" json:"skuTier" yaml:"skuTier"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#tags PublicIp#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#timeouts PublicIp#timeouts}
	Timeouts *PublicIpTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/public_ip#zones PublicIp#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

