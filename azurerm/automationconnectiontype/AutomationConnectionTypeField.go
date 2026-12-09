// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automationconnectiontype


type AutomationConnectionTypeField struct {
	// The name which should be used for this connection field definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_connection_type#name AutomationConnectionType#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of the connection field definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_connection_type#type AutomationConnectionType#type}
	Type *string `field:"required" json:"type" yaml:"type"`
	// Whether to set the isEncrypted flag of the connection field definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_connection_type#is_encrypted AutomationConnectionType#is_encrypted}
	IsEncrypted interface{} `field:"optional" json:"isEncrypted" yaml:"isEncrypted"`
	// Whether to set the isOptional flag of the connection field definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automation_connection_type#is_optional AutomationConnectionType#is_optional}
	IsOptional interface{} `field:"optional" json:"isOptional" yaml:"isOptional"`
}

