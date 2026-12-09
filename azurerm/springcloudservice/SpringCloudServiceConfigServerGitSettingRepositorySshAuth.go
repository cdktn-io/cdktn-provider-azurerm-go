// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudservice


type SpringCloudServiceConfigServerGitSettingRepositorySshAuth struct {
	// The SSH private key to access the Git repository, required when the URI starts with `git@` or `ssh://`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#private_key SpringCloudService#private_key}
	PrivateKey *string `field:"required" json:"privateKey" yaml:"privateKey"`
	// The host key of the Git repository server, should not include the algorithm prefix as covered by `host-key-algorithm`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#host_key SpringCloudService#host_key}
	HostKey *string `field:"optional" json:"hostKey" yaml:"hostKey"`
	// The host key algorithm. Required only if `host-key` exists.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#host_key_algorithm SpringCloudService#host_key_algorithm}
	HostKeyAlgorithm *string `field:"optional" json:"hostKeyAlgorithm" yaml:"hostKeyAlgorithm"`
	// Whether the Config Server instance will fail to start if the host_key does not match.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_service#strict_host_key_checking_enabled SpringCloudService#strict_host_key_checking_enabled}
	StrictHostKeyCheckingEnabled interface{} `field:"optional" json:"strictHostKeyCheckingEnabled" yaml:"strictHostKeyCheckingEnabled"`
}

