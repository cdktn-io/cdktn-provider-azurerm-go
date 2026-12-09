// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerapp


type ContainerAppTemplateAzureQueueScaleRule struct {
	// authentication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#authentication ContainerApp#authentication}
	Authentication interface{} `field:"required" json:"authentication" yaml:"authentication"`
	// The name of the Scaling Rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#name ContainerApp#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The value of the length of the queue to trigger scaling actions.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#queue_length ContainerApp#queue_length}
	QueueLength *float64 `field:"required" json:"queueLength" yaml:"queueLength"`
	// The name of the Azure Queue.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#queue_name ContainerApp#queue_name}
	QueueName *string `field:"required" json:"queueName" yaml:"queueName"`
}

