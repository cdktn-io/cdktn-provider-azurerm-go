// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package appconfiguration


type AppConfigurationReplica struct {
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration#location AppConfiguration#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the replica.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/app_configuration#name AppConfiguration#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

