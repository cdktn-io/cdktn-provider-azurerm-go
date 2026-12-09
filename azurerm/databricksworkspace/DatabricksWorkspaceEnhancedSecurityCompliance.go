// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package databricksworkspace


type DatabricksWorkspaceEnhancedSecurityCompliance struct {
	// Enables automatic cluster updates for this workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#automatic_cluster_update_enabled DatabricksWorkspace#automatic_cluster_update_enabled}
	AutomaticClusterUpdateEnabled interface{} `field:"optional" json:"automaticClusterUpdateEnabled" yaml:"automaticClusterUpdateEnabled"`
	// Enables compliance security profile for this workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#compliance_security_profile_enabled DatabricksWorkspace#compliance_security_profile_enabled}
	ComplianceSecurityProfileEnabled interface{} `field:"optional" json:"complianceSecurityProfileEnabled" yaml:"complianceSecurityProfileEnabled"`
	// A list of standards to enforce on this workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#compliance_security_profile_standards DatabricksWorkspace#compliance_security_profile_standards}
	ComplianceSecurityProfileStandards *[]*string `field:"optional" json:"complianceSecurityProfileStandards" yaml:"complianceSecurityProfileStandards"`
	// Enables enhanced security monitoring for this workspace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/databricks_workspace#enhanced_security_monitoring_enabled DatabricksWorkspace#enhanced_security_monitoring_enabled}
	EnhancedSecurityMonitoringEnabled interface{} `field:"optional" json:"enhancedSecurityMonitoringEnabled" yaml:"enhancedSecurityMonitoringEnabled"`
}

