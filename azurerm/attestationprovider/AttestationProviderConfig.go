// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package attestationprovider

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AttestationProviderConfig struct {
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
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#location AttestationProvider#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name which should be used for this Attestation Provider.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#name AttestationProvider#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#resource_group_name AttestationProvider#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#id AttestationProvider#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The base64 URI Encoded RFC 7519 JWT that should be used for the Attestation Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#open_enclave_policy_base64 AttestationProvider#open_enclave_policy_base64}
	OpenEnclavePolicyBase64 *string `field:"optional" json:"openEnclavePolicyBase64" yaml:"openEnclavePolicyBase64"`
	// A valid X.509 certificate (Section 4 of [RFC4648](https://tools.ietf.org/html/rfc4648)).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#policy_signing_certificate_data AttestationProvider#policy_signing_certificate_data}
	PolicySigningCertificateData *string `field:"optional" json:"policySigningCertificateData" yaml:"policySigningCertificateData"`
	// The base64 URI Encoded RFC 7519 JWT that should be used for the Attestation Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#sev_snp_policy_base64 AttestationProvider#sev_snp_policy_base64}
	SevSnpPolicyBase64 *string `field:"optional" json:"sevSnpPolicyBase64" yaml:"sevSnpPolicyBase64"`
	// The base64 URI Encoded RFC 7519 JWT that should be used for the Attestation Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#sgx_enclave_policy_base64 AttestationProvider#sgx_enclave_policy_base64}
	SgxEnclavePolicyBase64 *string `field:"optional" json:"sgxEnclavePolicyBase64" yaml:"sgxEnclavePolicyBase64"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#tags AttestationProvider#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#timeouts AttestationProvider#timeouts}
	Timeouts *AttestationProviderTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The base64 URI Encoded RFC 7519 JWT that should be used for the Attestation Policy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/attestation_provider#tpm_policy_base64 AttestationProvider#tpm_policy_base64}
	TpmPolicyBase64 *string `field:"optional" json:"tpmPolicyBase64" yaml:"tpmPolicyBase64"`
}

