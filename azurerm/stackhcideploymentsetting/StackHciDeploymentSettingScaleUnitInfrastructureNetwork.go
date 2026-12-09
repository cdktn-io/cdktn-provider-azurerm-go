// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnitInfrastructureNetwork struct {
	// A list of IPv4 addresses of the DNS servers in your environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#dns_server StackHciDeploymentSetting#dns_server}
	DnsServer *[]*string `field:"required" json:"dnsServer" yaml:"dnsServer"`
	// The default gateway that should be used for the provided IP address space.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#gateway StackHciDeploymentSetting#gateway}
	Gateway *string `field:"required" json:"gateway" yaml:"gateway"`
	// ip_pool block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#ip_pool StackHciDeploymentSetting#ip_pool}
	IpPool interface{} `field:"required" json:"ipPool" yaml:"ipPool"`
	// The subnet mask that matches the provided IP address space.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#subnet_mask StackHciDeploymentSetting#subnet_mask}
	SubnetMask *string `field:"required" json:"subnetMask" yaml:"subnetMask"`
	// Whether DHCP is enabled for hosts and cluster IPs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#dhcp_enabled StackHciDeploymentSetting#dhcp_enabled}
	DhcpEnabled interface{} `field:"optional" json:"dhcpEnabled" yaml:"dhcpEnabled"`
}

