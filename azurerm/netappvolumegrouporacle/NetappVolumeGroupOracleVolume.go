// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolumegrouporacle


type NetappVolumeGroupOracleVolume struct {
	// The ID of the Capacity Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#capacity_pool_id NetappVolumeGroupOracle#capacity_pool_id}
	CapacityPoolId *string `field:"required" json:"capacityPoolId" yaml:"capacityPoolId"`
	// export_policy_rule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#export_policy_rule NetappVolumeGroupOracle#export_policy_rule}
	ExportPolicyRule interface{} `field:"required" json:"exportPolicyRule" yaml:"exportPolicyRule"`
	// The name which should be used for this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#name NetappVolumeGroupOracle#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The target volume protocol expressed as a list.
	//
	// Protocol conversion between `NFSv3` and `NFSv4.1` and vice-versa is supported without recreating the volume group, however export policy rules must be updated accordingly to avoid configuration drift (e.g., when converting from `NFSv3` to `NFSv4.1`, set `nfsv3_enabled = false` and `nfsv41_enabled = true` in export policy rules).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#protocols NetappVolumeGroupOracle#protocols}
	Protocols *[]*string `field:"required" json:"protocols" yaml:"protocols"`
	// Volume security style.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#security_style NetappVolumeGroupOracle#security_style}
	SecurityStyle *string `field:"required" json:"securityStyle" yaml:"securityStyle"`
	// Volume security style.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#service_level NetappVolumeGroupOracle#service_level}
	ServiceLevel *string `field:"required" json:"serviceLevel" yaml:"serviceLevel"`
	// Whether the .snapshot (NFS clients) path of a volume is visible.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#snapshot_directory_visible NetappVolumeGroupOracle#snapshot_directory_visible}
	SnapshotDirectoryVisible interface{} `field:"required" json:"snapshotDirectoryVisible" yaml:"snapshotDirectoryVisible"`
	// The maximum Storage Quota allowed for a file system in Gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#storage_quota_in_gb NetappVolumeGroupOracle#storage_quota_in_gb}
	StorageQuotaInGb *float64 `field:"required" json:"storageQuotaInGb" yaml:"storageQuotaInGb"`
	// The ID of the Subnet the NetApp Volume resides in, which must have the `Microsoft.NetApp/volumes` delegation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#subnet_id NetappVolumeGroupOracle#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// Throughput of this volume in Mibps.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#throughput_in_mibps NetappVolumeGroupOracle#throughput_in_mibps}
	ThroughputInMibps *float64 `field:"required" json:"throughputInMibps" yaml:"throughputInMibps"`
	// A unique file path for the volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#volume_path NetappVolumeGroupOracle#volume_path}
	VolumePath *string `field:"required" json:"volumePath" yaml:"volumePath"`
	// Volume specification name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#volume_spec_name NetappVolumeGroupOracle#volume_spec_name}
	VolumeSpecName *string `field:"required" json:"volumeSpecName" yaml:"volumeSpecName"`
	// data_protection_replication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#data_protection_replication NetappVolumeGroupOracle#data_protection_replication}
	DataProtectionReplication *NetappVolumeGroupOracleVolumeDataProtectionReplication `field:"optional" json:"dataProtectionReplication" yaml:"dataProtectionReplication"`
	// data_protection_snapshot_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#data_protection_snapshot_policy NetappVolumeGroupOracle#data_protection_snapshot_policy}
	DataProtectionSnapshotPolicy *NetappVolumeGroupOracleVolumeDataProtectionSnapshotPolicy `field:"optional" json:"dataProtectionSnapshotPolicy" yaml:"dataProtectionSnapshotPolicy"`
	// The encryption key source, it can be `Microsoft.NetApp` for platform managed keys or `Microsoft.KeyVault` for customer-managed keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#encryption_key_source NetappVolumeGroupOracle#encryption_key_source}
	EncryptionKeySource *string `field:"optional" json:"encryptionKeySource" yaml:"encryptionKeySource"`
	// The Private Endpoint ID for Key Vault, which is required when using customer-managed keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#key_vault_private_endpoint_id NetappVolumeGroupOracle#key_vault_private_endpoint_id}
	KeyVaultPrivateEndpointId *string `field:"optional" json:"keyVaultPrivateEndpointId" yaml:"keyVaultPrivateEndpointId"`
	// Which network feature to use.
	//
	// This is a feature in public preview and for more information about it and how to register, refer to [Configure network features for an Azure NetApp Files volume](https://learn.microsoft.com/azure/azure-netapp-files/configure-network-features).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#network_features NetappVolumeGroupOracle#network_features}
	NetworkFeatures *string `field:"optional" json:"networkFeatures" yaml:"networkFeatures"`
	// The ID of the Proximity Placement Group (PPG).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#proximity_placement_group_id NetappVolumeGroupOracle#proximity_placement_group_id}
	ProximityPlacementGroupId *string `field:"optional" json:"proximityPlacementGroupId" yaml:"proximityPlacementGroupId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#tags NetappVolumeGroupOracle#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The availability zone to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume_group_oracle#zone NetappVolumeGroupOracle#zone}
	Zone *string `field:"optional" json:"zone" yaml:"zone"`
}

