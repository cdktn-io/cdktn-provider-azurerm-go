// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lbnatrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LbNatRuleConfig struct {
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
	// The port used for internal connections on the endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#backend_port LbNatRule#backend_port}
	BackendPort *float64 `field:"required" json:"backendPort" yaml:"backendPort"`
	// The name of the frontend IP configuration exposing this rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#frontend_ip_configuration_name LbNatRule#frontend_ip_configuration_name}
	FrontendIpConfigurationName *string `field:"required" json:"frontendIpConfigurationName" yaml:"frontendIpConfigurationName"`
	// The ID of the Load Balancer in which to create the NAT Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#loadbalancer_id LbNatRule#loadbalancer_id}
	LoadbalancerId *string `field:"required" json:"loadbalancerId" yaml:"loadbalancerId"`
	// The name of the NAT Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#name LbNatRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The transport protocol for the external endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#protocol LbNatRule#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#resource_group_name LbNatRule#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// A reference to backendAddressPool resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#backend_address_pool_id LbNatRule#backend_address_pool_id}
	BackendAddressPoolId *string `field:"optional" json:"backendAddressPoolId" yaml:"backendAddressPoolId"`
	// Whether the Floating IPs are enabled for this Load Balancer Rule.
	//
	// A floating IP is reassigned to a secondary server in case the primary server fails. Required to configure a SQL AlwaysOn Availability Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#floating_ip_enabled LbNatRule#floating_ip_enabled}
	FloatingIpEnabled interface{} `field:"optional" json:"floatingIpEnabled" yaml:"floatingIpEnabled"`
	// The port for the external endpoint. Port numbers for each Rule must be unique within the Load Balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#frontend_port LbNatRule#frontend_port}
	FrontendPort *float64 `field:"optional" json:"frontendPort" yaml:"frontendPort"`
	// The port range end for the external endpoint.
	//
	// This property is used together with BackendAddressPool and FrontendPortRangeStart. Individual inbound NAT rule port mappings will be created for each backend address from BackendAddressPool. Acceptable values range from 1 to 65534, inclusive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#frontend_port_end LbNatRule#frontend_port_end}
	FrontendPortEnd *float64 `field:"optional" json:"frontendPortEnd" yaml:"frontendPortEnd"`
	// The port range start for the external endpoint.
	//
	// This property is used together with BackendAddressPool and FrontendPortRangeEnd. Individual inbound NAT rule port mappings will be created for each backend address from BackendAddressPool. Acceptable values range from 1 to 65534, inclusive.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#frontend_port_start LbNatRule#frontend_port_start}
	FrontendPortStart *float64 `field:"optional" json:"frontendPortStart" yaml:"frontendPortStart"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#id LbNatRule#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The idle timeout in minutes for TCP connections.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#idle_timeout_in_minutes LbNatRule#idle_timeout_in_minutes}
	IdleTimeoutInMinutes *float64 `field:"optional" json:"idleTimeoutInMinutes" yaml:"idleTimeoutInMinutes"`
	// Whether TCP Reset is enabled for this Load Balancer Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#tcp_reset_enabled LbNatRule#tcp_reset_enabled}
	TcpResetEnabled interface{} `field:"optional" json:"tcpResetEnabled" yaml:"tcpResetEnabled"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_nat_rule#timeouts LbNatRule#timeouts}
	Timeouts *LbNatRuleTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

