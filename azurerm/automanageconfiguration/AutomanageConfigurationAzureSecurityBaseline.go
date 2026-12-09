// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package automanageconfiguration


type AutomanageConfigurationAzureSecurityBaseline struct {
	// The assignment type of the azure security baseline.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/automanage_configuration#assignment_type AutomanageConfiguration#assignment_type}
	AssignmentType *string `field:"optional" json:"assignmentType" yaml:"assignmentType"`
}

