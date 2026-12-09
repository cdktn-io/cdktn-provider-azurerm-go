// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package databricksworkspace


type DatabricksWorkspaceCustomParameters struct {
	// The ID of an Azure Machine Learning Workspace to link with Databricks Workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#machine_learning_workspace_id DatabricksWorkspace#machine_learning_workspace_id}
	MachineLearningWorkspaceId *string `field:"optional" json:"machineLearningWorkspaceId" yaml:"machineLearningWorkspaceId"`
	// Name of the NAT gateway for Secure Cluster Connectivity (No Public IP) workspace subnets (only for workspace with managed Virtual Network).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#nat_gateway_name DatabricksWorkspace#nat_gateway_name}
	NatGatewayName *string `field:"optional" json:"natGatewayName" yaml:"natGatewayName"`
	// Whether public IP Addresses are not allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#no_public_ip DatabricksWorkspace#no_public_ip}
	NoPublicIp interface{} `field:"optional" json:"noPublicIp" yaml:"noPublicIp"`
	// The name of the Private Subnet within the Virtual Network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#private_subnet_name DatabricksWorkspace#private_subnet_name}
	PrivateSubnetName *string `field:"optional" json:"privateSubnetName" yaml:"privateSubnetName"`
	// The resource ID of the `azurerm_subnet_network_security_group_association` resource which is referred to by the `private_subnet_name` field.
	//
	// This is the same as the ID of the subnet referred to by the `private_subnet_name` field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#private_subnet_network_security_group_association_id DatabricksWorkspace#private_subnet_network_security_group_association_id}
	PrivateSubnetNetworkSecurityGroupAssociationId *string `field:"optional" json:"privateSubnetNetworkSecurityGroupAssociationId" yaml:"privateSubnetNetworkSecurityGroupAssociationId"`
	// Name of the Public IP for No Public IP workspace with managed Virtual Network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#public_ip_name DatabricksWorkspace#public_ip_name}
	PublicIpName *string `field:"optional" json:"publicIpName" yaml:"publicIpName"`
	// The name of the Public Subnet within the Virtual Network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#public_subnet_name DatabricksWorkspace#public_subnet_name}
	PublicSubnetName *string `field:"optional" json:"publicSubnetName" yaml:"publicSubnetName"`
	// The resource ID of the `azurerm_subnet_network_security_group_association` resource which is referred to by the `public_subnet_name` field.
	//
	// This is the same as the ID of the subnet referred to by the `public_subnet_name` field.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#public_subnet_network_security_group_association_id DatabricksWorkspace#public_subnet_network_security_group_association_id}
	PublicSubnetNetworkSecurityGroupAssociationId *string `field:"optional" json:"publicSubnetNetworkSecurityGroupAssociationId" yaml:"publicSubnetNetworkSecurityGroupAssociationId"`
	// Default Databricks File Storage Account name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#storage_account_name DatabricksWorkspace#storage_account_name}
	StorageAccountName *string `field:"optional" json:"storageAccountName" yaml:"storageAccountName"`
	// Storage Account SKU name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#storage_account_sku_name DatabricksWorkspace#storage_account_sku_name}
	StorageAccountSkuName *string `field:"optional" json:"storageAccountSkuName" yaml:"storageAccountSkuName"`
	// The ID of a Virtual Network where this Databricks Cluster should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#virtual_network_id DatabricksWorkspace#virtual_network_id}
	VirtualNetworkId *string `field:"optional" json:"virtualNetworkId" yaml:"virtualNetworkId"`
	// Address prefix for Managed Virtual Network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#vnet_address_prefix DatabricksWorkspace#vnet_address_prefix}
	VnetAddressPrefix *string `field:"optional" json:"vnetAddressPrefix" yaml:"vnetAddressPrefix"`
}

