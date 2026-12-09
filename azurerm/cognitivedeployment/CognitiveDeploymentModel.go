// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package cognitivedeployment


type CognitiveDeploymentModel struct {
	// The format of the Cognitive Services Account Deployment model.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#format CognitiveDeployment#format}
	Format *string `field:"required" json:"format" yaml:"format"`
	// The name of the Cognitive Services Account Deployment model.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#name CognitiveDeployment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The version of Cognitive Services Account Deployment model.
	//
	// If `version` is not specified, the default version of the model at the time will be assigned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/cognitive_deployment#version CognitiveDeployment#version}
	Version *string `field:"optional" json:"version" yaml:"version"`
}

