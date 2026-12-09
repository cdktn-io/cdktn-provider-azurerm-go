// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskBaseImageTrigger struct {
	// The name which should be used for this trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#name ContainerRegistryTask#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#type ContainerRegistryTask#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Whether the trigger should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#enabled ContainerRegistryTask#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The endpoint URL for receiving the trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#update_trigger_endpoint ContainerRegistryTask#update_trigger_endpoint}
	UpdateTriggerEndpoint *string `field:"optional" json:"updateTriggerEndpoint" yaml:"updateTriggerEndpoint"`
	// Type of payload body for the trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#update_trigger_payload_type ContainerRegistryTask#update_trigger_payload_type}
	UpdateTriggerPayloadType *string `field:"optional" json:"updateTriggerPayloadType" yaml:"updateTriggerPayloadType"`
}

