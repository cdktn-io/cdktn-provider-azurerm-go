// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesfluxconfiguration


type KubernetesFluxConfigurationGitRepository struct {
	// The source reference type for the GitRepository object.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#reference_type KubernetesFluxConfiguration#reference_type}
	ReferenceType *string `field:"required" json:"referenceType" yaml:"referenceType"`
	// The source reference value for the GitRepository object.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#reference_value KubernetesFluxConfiguration#reference_value}
	ReferenceValue *string `field:"required" json:"referenceValue" yaml:"referenceValue"`
	// The URL to sync for the flux configuration git repository. It must start with `http://`, `https://`, `git@` or `ssh://`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#url KubernetesFluxConfiguration#url}
	Url *string `field:"required" json:"url" yaml:"url"`
	// The Base64-encoded HTTPS certificate authority contents used to access git private git repositories over HTTPS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#https_ca_cert_base64 KubernetesFluxConfiguration#https_ca_cert_base64}
	HttpsCaCertBase64 *string `field:"optional" json:"httpsCaCertBase64" yaml:"httpsCaCertBase64"`
	// The Base64-encoded HTTPS personal access token or password that will be used to access the repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#https_key_base64 KubernetesFluxConfiguration#https_key_base64}
	HttpsKeyBase64 *string `field:"optional" json:"httpsKeyBase64" yaml:"httpsKeyBase64"`
	// The plaintext HTTPS username used to access private git repositories over HTTPS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#https_user KubernetesFluxConfiguration#https_user}
	HttpsUser *string `field:"optional" json:"httpsUser" yaml:"httpsUser"`
	// The name of a local secret on the Kubernetes cluster to use as the authentication secret rather than the managed or user-provided configuration secrets.
	//
	// It can contain only lowercase letters, numbers, and hyphens (-). It must start and end with a lowercase letter or number.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#local_auth_reference KubernetesFluxConfiguration#local_auth_reference}
	LocalAuthReference *string `field:"optional" json:"localAuthReference" yaml:"localAuthReference"`
	// The OIDC provider used for workload identity federation authentication against git repositories.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#provider KubernetesFluxConfiguration#provider}
	Provider *string `field:"optional" json:"provider" yaml:"provider"`
	// The Base64-encoded known_hosts value containing public SSH keys required to access private git repositories over SSH.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#ssh_known_hosts_base64 KubernetesFluxConfiguration#ssh_known_hosts_base64}
	SshKnownHostsBase64 *string `field:"optional" json:"sshKnownHostsBase64" yaml:"sshKnownHostsBase64"`
	// The Base64-encoded SSH private key in PEM format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#ssh_private_key_base64 KubernetesFluxConfiguration#ssh_private_key_base64}
	SshPrivateKeyBase64 *string `field:"optional" json:"sshPrivateKeyBase64" yaml:"sshPrivateKeyBase64"`
	// The interval at which to re-reconcile the cluster git repository source with the remote.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#sync_interval_in_seconds KubernetesFluxConfiguration#sync_interval_in_seconds}
	SyncIntervalInSeconds *float64 `field:"optional" json:"syncIntervalInSeconds" yaml:"syncIntervalInSeconds"`
	// The maximum time to attempt to reconcile the cluster git repository source with the remote.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_flux_configuration#timeout_in_seconds KubernetesFluxConfiguration#timeout_in_seconds}
	TimeoutInSeconds *float64 `field:"optional" json:"timeoutInSeconds" yaml:"timeoutInSeconds"`
}

