// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistry

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ContainerRegistryConfig struct {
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
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#location ContainerRegistry#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Container Registry. Only Alphanumeric characters allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#name ContainerRegistry#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#resource_group_name ContainerRegistry#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The SKU name of the container registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#sku ContainerRegistry#sku}
	Sku *string `field:"required" json:"sku" yaml:"sku"`
	// Whether the admin user is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#admin_enabled ContainerRegistry#admin_enabled}
	AdminEnabled interface{} `field:"optional" json:"adminEnabled" yaml:"adminEnabled"`
	// Whether to allow anonymous (unauthenticated) pull access to this Container Registry.
	//
	// This is only supported on resources with the `Standard` or `Premium` SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#anonymous_pull_enabled ContainerRegistry#anonymous_pull_enabled}
	AnonymousPullEnabled interface{} `field:"optional" json:"anonymousPullEnabled" yaml:"anonymousPullEnabled"`
	// Whether to use Azure Resource Manager audience token for this Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#azuread_authentication_as_arm_policy_enabled ContainerRegistry#azuread_authentication_as_arm_policy_enabled}
	AzureadAuthenticationAsArmPolicyEnabled interface{} `field:"optional" json:"azureadAuthenticationAsArmPolicyEnabled" yaml:"azureadAuthenticationAsArmPolicyEnabled"`
	// Whether to enable dedicated data endpoints for this Container Registry.
	//
	// This is only supported on resources with the `Premium` SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#data_endpoint_enabled ContainerRegistry#data_endpoint_enabled}
	DataEndpointEnabled interface{} `field:"optional" json:"dataEndpointEnabled" yaml:"dataEndpointEnabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#encryption ContainerRegistry#encryption}.
	Encryption interface{} `field:"optional" json:"encryption" yaml:"encryption"`
	// Boolean value that indicates whether export policy is enabled.
	//
	// To set it to `false`, make sure the `public_network_access_enabled` is also set to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#export_policy_enabled ContainerRegistry#export_policy_enabled}
	ExportPolicyEnabled interface{} `field:"optional" json:"exportPolicyEnabled" yaml:"exportPolicyEnabled"`
	// georeplications block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#georeplications ContainerRegistry#georeplications}
	Georeplications interface{} `field:"optional" json:"georeplications" yaml:"georeplications"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#id ContainerRegistry#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// identity block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#identity ContainerRegistry#identity}
	Identity *ContainerRegistryIdentity `field:"optional" json:"identity" yaml:"identity"`
	// Whether to allow Container Registry Tasks to access a network-restricted Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#network_rule_bypass_for_tasks_enabled ContainerRegistry#network_rule_bypass_for_tasks_enabled}
	NetworkRuleBypassForTasksEnabled interface{} `field:"optional" json:"networkRuleBypassForTasksEnabled" yaml:"networkRuleBypassForTasksEnabled"`
	// Whether to allow trusted Azure services to access a network-restricted Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#network_rule_bypass_option ContainerRegistry#network_rule_bypass_option}
	NetworkRuleBypassOption *string `field:"optional" json:"networkRuleBypassOption" yaml:"networkRuleBypassOption"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#network_rule_set ContainerRegistry#network_rule_set}.
	NetworkRuleSet interface{} `field:"optional" json:"networkRuleSet" yaml:"networkRuleSet"`
	// Whether public network access is allowed for the container registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#public_network_access_enabled ContainerRegistry#public_network_access_enabled}
	PublicNetworkAccessEnabled interface{} `field:"optional" json:"publicNetworkAccessEnabled" yaml:"publicNetworkAccessEnabled"`
	// Boolean value that indicates whether quarantine policy is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#quarantine_policy_enabled ContainerRegistry#quarantine_policy_enabled}
	QuarantinePolicyEnabled interface{} `field:"optional" json:"quarantinePolicyEnabled" yaml:"quarantinePolicyEnabled"`
	// The number of days to retain an untagged manifest after which it gets purged.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#retention_policy_in_days ContainerRegistry#retention_policy_in_days}
	RetentionPolicyInDays *float64 `field:"optional" json:"retentionPolicyInDays" yaml:"retentionPolicyInDays"`
	// The Role Assignment mode of this Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#role_assignment_mode ContainerRegistry#role_assignment_mode}
	RoleAssignmentMode *string `field:"optional" json:"roleAssignmentMode" yaml:"roleAssignmentMode"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#tags ContainerRegistry#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#timeouts ContainerRegistry#timeouts}
	Timeouts *ContainerRegistryTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether zone redundancy is enabled for this Container Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry#zone_redundancy_enabled ContainerRegistry#zone_redundancy_enabled}
	ZoneRedundancyEnabled interface{} `field:"optional" json:"zoneRedundancyEnabled" yaml:"zoneRedundancyEnabled"`
}

