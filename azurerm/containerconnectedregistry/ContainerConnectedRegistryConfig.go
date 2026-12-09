// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerconnectedregistry

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ContainerConnectedRegistryConfig struct {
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
	// The ID of the Container Registry that this Connected Registry will reside in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#container_registry_id ContainerConnectedRegistry#container_registry_id}
	ContainerRegistryId *string `field:"required" json:"containerRegistryId" yaml:"containerRegistryId"`
	// The name which should be used for this Container Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#name ContainerConnectedRegistry#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the Container Registry Token which is used for synchronizing the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#sync_token_id ContainerConnectedRegistry#sync_token_id}
	SyncTokenId *string `field:"required" json:"syncTokenId" yaml:"syncTokenId"`
	// Whether the log auditing should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#audit_log_enabled ContainerConnectedRegistry#audit_log_enabled}
	AuditLogEnabled interface{} `field:"optional" json:"auditLogEnabled" yaml:"auditLogEnabled"`
	// A list of IDs of Container Registry Tokens, which are meant to be used by the clients to connect to the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#client_token_ids ContainerConnectedRegistry#client_token_ids}
	ClientTokenIds *[]*string `field:"optional" json:"clientTokenIds" yaml:"clientTokenIds"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#id ContainerConnectedRegistry#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The verbosity of the logs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#log_level ContainerConnectedRegistry#log_level}
	LogLevel *string `field:"optional" json:"logLevel" yaml:"logLevel"`
	// The mode of the Connected Registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#mode ContainerConnectedRegistry#mode}
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// notification block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#notification ContainerConnectedRegistry#notification}
	Notification interface{} `field:"optional" json:"notification" yaml:"notification"`
	// The ID of the parent registry. This can be either a Container Registry ID or a Connected Registry ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#parent_registry_id ContainerConnectedRegistry#parent_registry_id}
	ParentRegistryId *string `field:"optional" json:"parentRegistryId" yaml:"parentRegistryId"`
	// The period of time (in form of ISO8601) for which a message is available to sync before it is expired.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#sync_message_ttl ContainerConnectedRegistry#sync_message_ttl}
	SyncMessageTtl *string `field:"optional" json:"syncMessageTtl" yaml:"syncMessageTtl"`
	// The cron expression indicating the schedule that the Connected Registry will sync with its parent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#sync_schedule ContainerConnectedRegistry#sync_schedule}
	SyncSchedule *string `field:"optional" json:"syncSchedule" yaml:"syncSchedule"`
	// The time window (in form of ISO8601) during which sync is enabled for each schedule occurrence.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#sync_window ContainerConnectedRegistry#sync_window}
	SyncWindow *string `field:"optional" json:"syncWindow" yaml:"syncWindow"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_connected_registry#timeouts ContainerConnectedRegistry#timeouts}
	Timeouts *ContainerConnectedRegistryTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

