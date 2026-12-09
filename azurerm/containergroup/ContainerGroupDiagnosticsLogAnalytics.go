// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containergroup


type ContainerGroupDiagnosticsLogAnalytics struct {
	// The Workspace ID of the Log Analytics Workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#workspace_id ContainerGroup#workspace_id}
	WorkspaceId *string `field:"required" json:"workspaceId" yaml:"workspaceId"`
	// The Workspace Key of the Log Analytics Workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#workspace_key ContainerGroup#workspace_key}
	WorkspaceKey *string `field:"required" json:"workspaceKey" yaml:"workspaceKey"`
	// The log type which should be used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#log_type ContainerGroup#log_type}
	LogType *string `field:"optional" json:"logType" yaml:"logType"`
	// Any metadata required for Log Analytics.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_group#metadata ContainerGroup#metadata}
	Metadata *map[string]*string `field:"optional" json:"metadata" yaml:"metadata"`
}

