// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolNetworkConfigurationEndpointConfiguration struct {
	// The port number on the compute node.
	//
	// Acceptable values are between `1` and `65535` except for `29876`, `29877` as these are reserved.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#backend_port BatchPool#backend_port}
	BackendPort *float64 `field:"required" json:"backendPort" yaml:"backendPort"`
	// The range of external ports that will be used to provide inbound access to the backendPort on individual compute nodes in the format of `1000-1100`.
	//
	// Acceptable values range between `1` and `65534` except ports from `50000` to `55000` which are reserved by the Batch service. All ranges within a pool must be distinct and cannot overlap.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#frontend_port_range BatchPool#frontend_port_range}
	FrontendPortRange *string `field:"required" json:"frontendPortRange" yaml:"frontendPortRange"`
	// The name of the endpoint.
	//
	// The name must be unique within a Batch pool, can contain letters, numbers, underscores, periods, and hyphens. Names must start with a letter or number, must end with a letter, number, or underscore, and cannot exceed 77 characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#name BatchPool#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The protocol of the endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#protocol BatchPool#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// network_security_group_rules block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#network_security_group_rules BatchPool#network_security_group_rules}
	NetworkSecurityGroupRules interface{} `field:"optional" json:"networkSecurityGroupRules" yaml:"networkSecurityGroupRules"`
}

