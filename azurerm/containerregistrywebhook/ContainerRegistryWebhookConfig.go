// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerregistrywebhook

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ContainerRegistryWebhookConfig struct {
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
	// A list of actions that trigger the Webhook to post notifications. At least one action needs to be specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#actions ContainerRegistryWebhook#actions}
	Actions *[]*string `field:"required" json:"actions" yaml:"actions"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#location ContainerRegistryWebhook#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Container Registry Webhook. Only Alphanumeric characters allowed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#name ContainerRegistryWebhook#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Name of Container registry this Webhook belongs to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#registry_name ContainerRegistryWebhook#registry_name}
	RegistryName *string `field:"required" json:"registryName" yaml:"registryName"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#resource_group_name ContainerRegistryWebhook#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The service URI for the Webhook to post notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#service_uri ContainerRegistryWebhook#service_uri}
	ServiceUri *string `field:"required" json:"serviceUri" yaml:"serviceUri"`
	// Custom headers that will be added to the webhook notifications request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#custom_headers ContainerRegistryWebhook#custom_headers}
	CustomHeaders *map[string]*string `field:"optional" json:"customHeaders" yaml:"customHeaders"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#id ContainerRegistryWebhook#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The scope of repositories that can trigger an event.
	//
	// For example, `foo:*` means events for all tags under repository `foo`. `foo:bar` means events for `foo:bar` only. `foo` is equivalent to `foo:latest`. Empty means all events.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#scope ContainerRegistryWebhook#scope}
	Scope *string `field:"optional" json:"scope" yaml:"scope"`
	// Whether this Webhook triggers notifications.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#status ContainerRegistryWebhook#status}
	Status *string `field:"optional" json:"status" yaml:"status"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#tags ContainerRegistryWebhook#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_registry_webhook#timeouts ContainerRegistryWebhook#timeouts}
	Timeouts *ContainerRegistryWebhookTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

