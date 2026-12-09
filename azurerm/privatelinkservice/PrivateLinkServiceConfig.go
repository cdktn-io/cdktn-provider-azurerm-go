// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package privatelinkservice

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PrivateLinkServiceConfig struct {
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
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#location PrivateLinkService#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of this Private Link Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#name PrivateLinkService#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// nat_ip_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#nat_ip_configuration PrivateLinkService#nat_ip_configuration}
	NatIpConfiguration interface{} `field:"required" json:"natIpConfiguration" yaml:"natIpConfiguration"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#resource_group_name PrivateLinkService#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A list of Subscription UUID/GUID's that will be automatically be able to use this Private Link Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#auto_approval_subscription_ids PrivateLinkService#auto_approval_subscription_ids}
	AutoApprovalSubscriptionIds *[]*string `field:"optional" json:"autoApprovalSubscriptionIds" yaml:"autoApprovalSubscriptionIds"`
	// The destination IP address of the Private Link Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#destination_ip_address PrivateLinkService#destination_ip_address}
	DestinationIpAddress *string `field:"optional" json:"destinationIpAddress" yaml:"destinationIpAddress"`
	// List of FQDNs allowed for the Private Link Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#fqdns PrivateLinkService#fqdns}
	Fqdns *[]*string `field:"optional" json:"fqdns" yaml:"fqdns"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#id PrivateLinkService#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// A list of Frontend IP Configuration IDs from a Standard Load Balancer, where traffic from the Private Link Service should be routed.
	//
	// You can use Load Balancer Rules to direct this traffic to appropriate backend pools where your applications are running.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#load_balancer_frontend_ip_configuration_ids PrivateLinkService#load_balancer_frontend_ip_configuration_ids}
	LoadBalancerFrontendIpConfigurationIds *[]*string `field:"optional" json:"loadBalancerFrontendIpConfigurationIds" yaml:"loadBalancerFrontendIpConfigurationIds"`
	// Whether the Private Link Service should support the proxy protocol.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#proxy_protocol_enabled PrivateLinkService#proxy_protocol_enabled}
	ProxyProtocolEnabled interface{} `field:"optional" json:"proxyProtocolEnabled" yaml:"proxyProtocolEnabled"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#tags PrivateLinkService#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#timeouts PrivateLinkService#timeouts}
	Timeouts *PrivateLinkServiceTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// A list of Subscription UUID/GUID's that will be able to see this Private Link Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/private_link_service#visibility_subscription_ids PrivateLinkService#visibility_subscription_ids}
	VisibilitySubscriptionIds *[]*string `field:"optional" json:"visibilitySubscriptionIds" yaml:"visibilitySubscriptionIds"`
}

