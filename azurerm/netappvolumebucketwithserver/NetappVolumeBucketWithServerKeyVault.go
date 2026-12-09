// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolumebucketwithserver


type NetappVolumeBucketWithServerKeyVault struct {
	// The URI of the Azure Key Vault that stores the bucket server certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket_with_server#certificate_key_vault_uri NetappVolumeBucketWithServer#certificate_key_vault_uri}
	CertificateKeyVaultUri *string `field:"required" json:"certificateKeyVaultUri" yaml:"certificateKeyVaultUri"`
	// The name of the certificate object inside the Key Vault.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket_with_server#certificate_name NetappVolumeBucketWithServer#certificate_name}
	CertificateName *string `field:"required" json:"certificateName" yaml:"certificateName"`
	// The URI of the Azure Key Vault used to store the generated bucket access and secret keys.
	//
	// May be the same vault as `certificate_key_vault_uri` but the documentation recommends using two separate vaults.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket_with_server#credentials_key_vault_uri NetappVolumeBucketWithServer#credentials_key_vault_uri}
	CredentialsKeyVaultUri *string `field:"required" json:"credentialsKeyVaultUri" yaml:"credentialsKeyVaultUri"`
	// The name of the secret in `credentials_key_vault_uri` that stores the generated bucket credentials.
	//
	// The Key Vault Secret value is a JSON document with `access_key_id` and `secret_access_key` properties.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_bucket_with_server#credentials_secret_name NetappVolumeBucketWithServer#credentials_secret_name}
	CredentialsSecretName *string `field:"required" json:"credentialsSecretName" yaml:"credentialsSecretName"`
}

