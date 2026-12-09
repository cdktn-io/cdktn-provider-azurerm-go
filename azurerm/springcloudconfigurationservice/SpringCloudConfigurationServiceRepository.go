// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudconfigurationservice


type SpringCloudConfigurationServiceRepository struct {
	// The label of the repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#label SpringCloudConfigurationService#label}
	Label *string `field:"required" json:"label" yaml:"label"`
	// The name which should be used for this repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#name SpringCloudConfigurationService#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The collection of patterns of the repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#patterns SpringCloudConfigurationService#patterns}
	Patterns *[]*string `field:"required" json:"patterns" yaml:"patterns"`
	// The URI of the repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#uri SpringCloudConfigurationService#uri}
	Uri *string `field:"required" json:"uri" yaml:"uri"`
	// The ID of the Certificate Authority used when retrieving the Git Repository via HTTPS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#ca_certificate_id SpringCloudConfigurationService#ca_certificate_id}
	CaCertificateId *string `field:"optional" json:"caCertificateId" yaml:"caCertificateId"`
	// The SSH public key of git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#host_key SpringCloudConfigurationService#host_key}
	HostKey *string `field:"optional" json:"hostKey" yaml:"hostKey"`
	// The SSH key algorithm of git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#host_key_algorithm SpringCloudConfigurationService#host_key_algorithm}
	HostKeyAlgorithm *string `field:"optional" json:"hostKeyAlgorithm" yaml:"hostKeyAlgorithm"`
	// The password of git repository basic auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#password SpringCloudConfigurationService#password}
	Password *string `field:"optional" json:"password" yaml:"password"`
	// The SSH private key of git repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#private_key SpringCloudConfigurationService#private_key}
	PrivateKey *string `field:"optional" json:"privateKey" yaml:"privateKey"`
	// A list of search paths of the repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#search_paths SpringCloudConfigurationService#search_paths}
	SearchPaths *[]*string `field:"optional" json:"searchPaths" yaml:"searchPaths"`
	// Whether to enable the strict host key checking.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#strict_host_key_checking SpringCloudConfigurationService#strict_host_key_checking}
	StrictHostKeyChecking interface{} `field:"optional" json:"strictHostKeyChecking" yaml:"strictHostKeyChecking"`
	// The username of git repository basic auth.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_configuration_service#username SpringCloudConfigurationService#username}
	Username *string `field:"optional" json:"username" yaml:"username"`
}

