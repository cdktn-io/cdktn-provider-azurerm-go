// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagediscoveryworkspace


type StorageDiscoveryWorkspaceScope struct {
	// The display name for this scope.
	//
	// Cannot start or end with a number, space, or hyphen, and cannot contain consecutive hyphens or spaces.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_discovery_workspace#display_name StorageDiscoveryWorkspace#display_name}
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// A set of Azure resource type strings to include in this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_discovery_workspace#resource_types StorageDiscoveryWorkspace#resource_types}
	ResourceTypes *[]*string `field:"required" json:"resourceTypes" yaml:"resourceTypes"`
	// A set of tag keys used to filter resources. Resources with any of these tag keys will be included.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_discovery_workspace#tag_keys_only StorageDiscoveryWorkspace#tag_keys_only}
	TagKeysOnly *[]*string `field:"optional" json:"tagKeysOnly" yaml:"tagKeysOnly"`
	// A map of tag key-value pairs that resources must have to be included in this scope.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_discovery_workspace#tags StorageDiscoveryWorkspace#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

