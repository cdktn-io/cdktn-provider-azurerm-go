// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package securitycenterassessment


type SecurityCenterAssessmentStatus struct {
	// The programmatic code of the assessment status.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_assessment#code SecurityCenterAssessment#code}
	Code *string `field:"required" json:"code" yaml:"code"`
	// The cause of the assessment status.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_assessment#cause SecurityCenterAssessment#cause}
	Cause *string `field:"optional" json:"cause" yaml:"cause"`
	// The human readable description of the assessment status.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/security_center_assessment#description SecurityCenterAssessment#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
}

