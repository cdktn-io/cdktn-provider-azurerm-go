// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package stackhcideploymentsetting


type StackHciDeploymentSettingScaleUnit struct {
	// The full name of the Active Directory Organizational Unit container object prepared for the deployment, including the domain components.
	//
	// For example: `OU=HCI01,DC=contoso,DC=com`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#active_directory_organizational_unit_path StackHciDeploymentSetting#active_directory_organizational_unit_path}
	ActiveDirectoryOrganizationalUnitPath *string `field:"required" json:"activeDirectoryOrganizationalUnitPath" yaml:"activeDirectoryOrganizationalUnitPath"`
	// cluster block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#cluster StackHciDeploymentSetting#cluster}
	Cluster *StackHciDeploymentSettingScaleUnitCluster `field:"required" json:"cluster" yaml:"cluster"`
	// The FQDN for deploying cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#domain_fqdn StackHciDeploymentSetting#domain_fqdn}
	DomainFqdn *string `field:"required" json:"domainFqdn" yaml:"domainFqdn"`
	// host_network block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#host_network StackHciDeploymentSetting#host_network}
	HostNetwork *StackHciDeploymentSettingScaleUnitHostNetwork `field:"required" json:"hostNetwork" yaml:"hostNetwork"`
	// infrastructure_network block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#infrastructure_network StackHciDeploymentSetting#infrastructure_network}
	InfrastructureNetwork interface{} `field:"required" json:"infrastructureNetwork" yaml:"infrastructureNetwork"`
	// The name prefix to deploy cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#name_prefix StackHciDeploymentSetting#name_prefix}
	NamePrefix *string `field:"required" json:"namePrefix" yaml:"namePrefix"`
	// optional_service block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#optional_service StackHciDeploymentSetting#optional_service}
	OptionalService *StackHciDeploymentSettingScaleUnitOptionalService `field:"required" json:"optionalService" yaml:"optionalService"`
	// physical_node block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#physical_node StackHciDeploymentSetting#physical_node}
	PhysicalNode interface{} `field:"required" json:"physicalNode" yaml:"physicalNode"`
	// The URI to the Key Vault or secret store.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#secrets_location StackHciDeploymentSetting#secrets_location}
	SecretsLocation *string `field:"required" json:"secretsLocation" yaml:"secretsLocation"`
	// storage block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#storage StackHciDeploymentSetting#storage}
	Storage *StackHciDeploymentSettingScaleUnitStorage `field:"required" json:"storage" yaml:"storage"`
	// Whether to enable BitLocker for boot volume.
	//
	// When set to `true`, BitLocker XTS_AES 256-bit encryption is enabled for all data-at-rest on the OS volume of your Azure Stack HCI cluster. This setting is TPM-hardware dependent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#bitlocker_boot_volume_enabled StackHciDeploymentSetting#bitlocker_boot_volume_enabled}
	BitlockerBootVolumeEnabled interface{} `field:"optional" json:"bitlockerBootVolumeEnabled" yaml:"bitlockerBootVolumeEnabled"`
	// Whether to enable BitLocker for data volume.
	//
	// When set to `true`, BitLocker XTS-AES 256-bit encryption is enabled for all data-at-rest on your Azure Stack HCI cluster shared volumes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#bitlocker_data_volume_enabled StackHciDeploymentSetting#bitlocker_data_volume_enabled}
	BitlockerDataVolumeEnabled interface{} `field:"optional" json:"bitlockerDataVolumeEnabled" yaml:"bitlockerDataVolumeEnabled"`
	// Whether to enable credential guard.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#credential_guard_enabled StackHciDeploymentSetting#credential_guard_enabled}
	CredentialGuardEnabled interface{} `field:"optional" json:"credentialGuardEnabled" yaml:"credentialGuardEnabled"`
	// Whether to enable drift control. When set to `true`, the security baseline is re-applied regularly.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#drift_control_enabled StackHciDeploymentSetting#drift_control_enabled}
	DriftControlEnabled interface{} `field:"optional" json:"driftControlEnabled" yaml:"driftControlEnabled"`
	// Whether to enable DRTM protection.
	//
	// When set to `true`, Secure Boot is enabled on your Azure HCI cluster. This setting is hardware dependent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#drtm_protection_enabled StackHciDeploymentSetting#drtm_protection_enabled}
	DrtmProtectionEnabled interface{} `field:"optional" json:"drtmProtectionEnabled" yaml:"drtmProtectionEnabled"`
	// Whether to collect log data to facilitate quicker issue resolution.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#episodic_data_upload_enabled StackHciDeploymentSetting#episodic_data_upload_enabled}
	EpisodicDataUploadEnabled interface{} `field:"optional" json:"episodicDataUploadEnabled" yaml:"episodicDataUploadEnabled"`
	// Whether to store data sent to Microsoft in EU.
	//
	// The log and diagnostic data is sent to the appropriate diagnostics servers depending upon where your cluster resides. Setting this to `false` results in all data sent to Microsoft to be stored outside of the EU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#eu_location_enabled StackHciDeploymentSetting#eu_location_enabled}
	EuLocationEnabled interface{} `field:"optional" json:"euLocationEnabled" yaml:"euLocationEnabled"`
	// Whether to enable HVCI protection. When set to `true`, Hypervisor-protected Code Integrity is enabled on your Azure HCI cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#hvci_protection_enabled StackHciDeploymentSetting#hvci_protection_enabled}
	HvciProtectionEnabled interface{} `field:"optional" json:"hvciProtectionEnabled" yaml:"hvciProtectionEnabled"`
	// Whether to enable side channel mitigation.
	//
	// When set to `true`, all side channel mitigations are enabled on your Azure HCI cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#side_channel_mitigation_enabled StackHciDeploymentSetting#side_channel_mitigation_enabled}
	SideChannelMitigationEnabled interface{} `field:"optional" json:"sideChannelMitigationEnabled" yaml:"sideChannelMitigationEnabled"`
	// Whether to enable SMB cluster encryption. When set to `true`, cluster east-west traffic is encrypted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#smb_cluster_encryption_enabled StackHciDeploymentSetting#smb_cluster_encryption_enabled}
	SmbClusterEncryptionEnabled interface{} `field:"optional" json:"smbClusterEncryptionEnabled" yaml:"smbClusterEncryptionEnabled"`
	// Whether to enable SMB signing.
	//
	// When set to `true`, the SMB default instance requires sign in for the client and server services.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#smb_signing_enabled StackHciDeploymentSetting#smb_signing_enabled}
	SmbSigningEnabled interface{} `field:"optional" json:"smbSigningEnabled" yaml:"smbSigningEnabled"`
	// Whether the telemetry data will be sent to Microsoft.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#streaming_data_client_enabled StackHciDeploymentSetting#streaming_data_client_enabled}
	StreamingDataClientEnabled interface{} `field:"optional" json:"streamingDataClientEnabled" yaml:"streamingDataClientEnabled"`
	// Whether to enable WDAC.
	//
	// When set to `true`, applications and the code that you can run on your Azure Stack HCI cluster are limited.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/stack_hci_deployment_setting#wdac_enabled StackHciDeploymentSetting#wdac_enabled}
	WdacEnabled interface{} `field:"optional" json:"wdacEnabled" yaml:"wdacEnabled"`
}

