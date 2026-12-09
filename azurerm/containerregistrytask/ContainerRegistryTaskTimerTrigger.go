// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrytask


type ContainerRegistryTaskTimerTrigger struct {
	// The name which should be used for this trigger.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#name ContainerRegistryTask#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The CRON expression for the task schedule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#schedule ContainerRegistryTask#schedule}
	Schedule *string `field:"required" json:"schedule" yaml:"schedule"`
	// Whether the trigger should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_task#enabled ContainerRegistryTask#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
}

