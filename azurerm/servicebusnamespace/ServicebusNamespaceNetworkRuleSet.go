// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicebusnamespace


type ServicebusNamespaceNetworkRuleSet struct {
	// The default action for the Network Rule Set.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_namespace#default_action ServicebusNamespace#default_action}
	DefaultAction *string `field:"optional" json:"defaultAction" yaml:"defaultAction"`
	// One or more IP Addresses, or CIDR Blocks which should be able to access the Service Bus Namespace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_namespace#ip_rules ServicebusNamespace#ip_rules}
	IpRules *[]*string `field:"optional" json:"ipRules" yaml:"ipRules"`
	// network_rules block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_namespace#network_rules ServicebusNamespace#network_rules}
	NetworkRules interface{} `field:"optional" json:"networkRules" yaml:"networkRules"`
	// Whether to allow traffic over public network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_namespace#public_network_access_enabled ServicebusNamespace#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// Whether Azure Services that are known and trusted for this resource type are allowed to bypass the firewall configuration.
	//
	// See [Trusted Microsoft Services](https://github.com/MicrosoftDocs/azure-docs/blob/master/articles/service-bus-messaging/includes/service-bus-trusted-services.md).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/servicebus_namespace#trusted_services_allowed ServicebusNamespace#trusted_services_allowed}
	TrustedServicesAllowed interface{} `field:"optional" json:"trustedServicesAllowed" yaml:"trustedServicesAllowed"`
}

