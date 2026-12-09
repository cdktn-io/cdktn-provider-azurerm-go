// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package healthcarefhirservice


type HealthcareFhirServiceOciArtifact struct {
	// An Azure container registry used for export operations of the service instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_fhir_service#login_server HealthcareFhirService#login_server}
	LoginServer *string `field:"required" json:"loginServer" yaml:"loginServer"`
	// A digest of an image within Azure container registry used for export operations of the service instance to narrow the artifacts down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_fhir_service#digest HealthcareFhirService#digest}
	Digest *string `field:"optional" json:"digest" yaml:"digest"`
	// An image within Azure container registry used for export operations of the service instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/healthcare_fhir_service#image_name HealthcareFhirService#image_name}
	ImageName *string `field:"optional" json:"imageName" yaml:"imageName"`
}

