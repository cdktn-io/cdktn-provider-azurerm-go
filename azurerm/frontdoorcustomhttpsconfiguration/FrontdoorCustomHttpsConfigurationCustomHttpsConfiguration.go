// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package frontdoorcustomhttpsconfiguration


type FrontdoorCustomHttpsConfigurationCustomHttpsConfiguration struct {
	// The name of the Key Vault Secret representing the full certificate PFX.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_custom_https_configuration#azure_key_vault_certificate_secret_name FrontdoorCustomHttpsConfiguration#azure_key_vault_certificate_secret_name}
	AzureKeyVaultCertificateSecretName *string `field:"optional" json:"azureKeyVaultCertificateSecretName" yaml:"azureKeyVaultCertificateSecretName"`
	// The version of the Key Vault Secret representing the full certificate PFX.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_custom_https_configuration#azure_key_vault_certificate_secret_version FrontdoorCustomHttpsConfiguration#azure_key_vault_certificate_secret_version}
	AzureKeyVaultCertificateSecretVersion *string `field:"optional" json:"azureKeyVaultCertificateSecretVersion" yaml:"azureKeyVaultCertificateSecretVersion"`
	// The ID of the Key Vault containing the SSL certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_custom_https_configuration#azure_key_vault_certificate_vault_id FrontdoorCustomHttpsConfiguration#azure_key_vault_certificate_vault_id}
	AzureKeyVaultCertificateVaultId *string `field:"optional" json:"azureKeyVaultCertificateVaultId" yaml:"azureKeyVaultCertificateVaultId"`
	// Certificate source to encrypt `HTTPS` traffic with.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/frontdoor_custom_https_configuration#certificate_source FrontdoorCustomHttpsConfiguration#certificate_source}
	CertificateSource *string `field:"optional" json:"certificateSource" yaml:"certificateSource"`
}

