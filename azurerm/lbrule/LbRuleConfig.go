// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lbrule

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LbRuleConfig struct {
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
	// The port used for internal connections on the endpoint. A port of `0` means "Any Port".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#backend_port LbRule#backend_port}
	BackendPort *float64 `field:"required" json:"backendPort" yaml:"backendPort"`
	// The name of the frontend IP configuration to which the rule is associated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#frontend_ip_configuration_name LbRule#frontend_ip_configuration_name}
	FrontendIpConfigurationName *string `field:"required" json:"frontendIpConfigurationName" yaml:"frontendIpConfigurationName"`
	// The port for the external endpoint.
	//
	// Port numbers for each Rule must be unique within the Load Balancer. A port of `0` means "Any Port".
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#frontend_port LbRule#frontend_port}
	FrontendPort *float64 `field:"required" json:"frontendPort" yaml:"frontendPort"`
	// The ID of the Load Balancer in which to create the Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#loadbalancer_id LbRule#loadbalancer_id}
	LoadbalancerId *string `field:"required" json:"loadbalancerId" yaml:"loadbalancerId"`
	// The name of the LB Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#name LbRule#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The transport protocol for the external endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#protocol LbRule#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// A list of reference to a Backend Address Pool over which this Load Balancing Rule operates.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#backend_address_pool_ids LbRule#backend_address_pool_ids}
	BackendAddressPoolIds *[]*string `field:"optional" json:"backendAddressPoolIds" yaml:"backendAddressPoolIds"`
	// Whether SNAT is enabled for this Load Balancer Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#disable_outbound_snat LbRule#disable_outbound_snat}
	DisableOutboundSnat interface{} `field:"optional" json:"disableOutboundSnat" yaml:"disableOutboundSnat"`
	// Whether the Floating IPs are enabled for this Load Balancer Rule.
	//
	// A floating IP is reassigned to a secondary server in case the primary server fails. Required to configure a SQL AlwaysOn Availability Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#floating_ip_enabled LbRule#floating_ip_enabled}
	FloatingIpEnabled interface{} `field:"optional" json:"floatingIpEnabled" yaml:"floatingIpEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#id LbRule#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The idle timeout in minutes for TCP connections.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#idle_timeout_in_minutes LbRule#idle_timeout_in_minutes}
	IdleTimeoutInMinutes *float64 `field:"optional" json:"idleTimeoutInMinutes" yaml:"idleTimeoutInMinutes"`
	// The load balancing distribution type to be used by the Load Balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#load_distribution LbRule#load_distribution}
	LoadDistribution *string `field:"optional" json:"loadDistribution" yaml:"loadDistribution"`
	// A reference to a Probe used by this Load Balancing Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#probe_id LbRule#probe_id}
	ProbeId *string `field:"optional" json:"probeId" yaml:"probeId"`
	// Whether TCP Reset is enabled for this Load Balancer Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#tcp_reset_enabled LbRule#tcp_reset_enabled}
	TcpResetEnabled interface{} `field:"optional" json:"tcpResetEnabled" yaml:"tcpResetEnabled"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/lb_rule#timeouts LbRule#timeouts}
	Timeouts *LbRuleTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

