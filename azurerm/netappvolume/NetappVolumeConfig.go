// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolume

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NetappVolumeConfig struct {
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
	// The name of the NetApp account in which the NetApp Pool should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#account_name NetappVolume#account_name}
	AccountName *string `field:"required" json:"accountName" yaml:"accountName"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#location NetappVolume#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the NetApp Volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#name NetappVolume#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the NetApp pool in which the NetApp Volume should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#pool_name NetappVolume#pool_name}
	PoolName *string `field:"required" json:"poolName" yaml:"poolName"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#resource_group_name NetappVolume#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// The target performance of the file system.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#service_level NetappVolume#service_level}
	ServiceLevel *string `field:"required" json:"serviceLevel" yaml:"serviceLevel"`
	// The maximum Storage Quota allowed for a file system in Gigabytes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#storage_quota_in_gb NetappVolume#storage_quota_in_gb}
	StorageQuotaInGb *float64 `field:"required" json:"storageQuotaInGb" yaml:"storageQuotaInGb"`
	// The ID of the Subnet the NetApp Volume resides in, which must have the `Microsoft.NetApp/volumes` delegation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#subnet_id NetappVolume#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
	// A unique file path for the volume. Used when creating mount targets.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#volume_path NetappVolume#volume_path}
	VolumePath *string `field:"required" json:"volumePath" yaml:"volumePath"`
	// While auto splitting the short term clone volume, if the parent pool does not have enough space to accommodate the volume after split, it will be automatically resized, which will lead to increased billing.
	//
	// To accept capacity pool size auto grow and create a short term clone volume, set the property as accepted. Can only be used in conjunction with `create_from_snapshot_resource_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#accept_grow_capacity_pool_for_short_term_clone_split NetappVolume#accept_grow_capacity_pool_for_short_term_clone_split}
	AcceptGrowCapacityPoolForShortTermCloneSplit *string `field:"optional" json:"acceptGrowCapacityPoolForShortTermCloneSplit" yaml:"acceptGrowCapacityPoolForShortTermCloneSplit"`
	// Whether the NetApp Volume is enabled for Azure VMware Solution (AVS) datastore purpose.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#azure_vmware_data_store_enabled NetappVolume#azure_vmware_data_store_enabled}
	AzureVmwareDataStoreEnabled interface{} `field:"optional" json:"azureVmwareDataStoreEnabled" yaml:"azureVmwareDataStoreEnabled"`
	// Whether the large volume runs in Breakthrough Mode, placing it on dedicated capacity that delivers higher throughput and larger capacity.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#breakthrough_mode_enabled NetappVolume#breakthrough_mode_enabled}
	BreakthroughModeEnabled interface{} `field:"optional" json:"breakthroughModeEnabled" yaml:"breakthroughModeEnabled"`
	// cool_access block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#cool_access NetappVolume#cool_access}
	CoolAccess *NetappVolumeCoolAccess `field:"optional" json:"coolAccess" yaml:"coolAccess"`
	// Creates volume from snapshot.
	//
	// Following properties must be the same as the original volume where the snapshot was taken from: `protocols`, `subnet_id`, `location`, `service_level`, `resource_group_name` and `account_name`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#create_from_snapshot_resource_id NetappVolume#create_from_snapshot_resource_id}
	CreateFromSnapshotResourceId *string `field:"optional" json:"createFromSnapshotResourceId" yaml:"createFromSnapshotResourceId"`
	// data_protection_advanced_ransomware block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#data_protection_advanced_ransomware NetappVolume#data_protection_advanced_ransomware}
	DataProtectionAdvancedRansomware *NetappVolumeDataProtectionAdvancedRansomware `field:"optional" json:"dataProtectionAdvancedRansomware" yaml:"dataProtectionAdvancedRansomware"`
	// data_protection_backup_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#data_protection_backup_policy NetappVolume#data_protection_backup_policy}
	DataProtectionBackupPolicy *NetappVolumeDataProtectionBackupPolicy `field:"optional" json:"dataProtectionBackupPolicy" yaml:"dataProtectionBackupPolicy"`
	// data_protection_replication block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#data_protection_replication NetappVolume#data_protection_replication}
	DataProtectionReplication *NetappVolumeDataProtectionReplication `field:"optional" json:"dataProtectionReplication" yaml:"dataProtectionReplication"`
	// data_protection_snapshot_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#data_protection_snapshot_policy NetappVolume#data_protection_snapshot_policy}
	DataProtectionSnapshotPolicy *NetappVolumeDataProtectionSnapshotPolicy `field:"optional" json:"dataProtectionSnapshotPolicy" yaml:"dataProtectionSnapshotPolicy"`
	// The encryption key source, it can be `Microsoft.NetApp` for platform managed keys or `Microsoft.KeyVault` for customer-managed keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#encryption_key_source NetappVolume#encryption_key_source}
	EncryptionKeySource *string `field:"optional" json:"encryptionKeySource" yaml:"encryptionKeySource"`
	// export_policy_rule block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#export_policy_rule NetappVolume#export_policy_rule}
	ExportPolicyRule interface{} `field:"optional" json:"exportPolicyRule" yaml:"exportPolicyRule"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#id NetappVolume#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Enable to allow Kerberos secured volumes.
	//
	// Requires appropriate export rules as well as the parent `azurerm_netapp_account` having a defined AD connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_enabled NetappVolume#kerberos_enabled}
	KerberosEnabled interface{} `field:"optional" json:"kerberosEnabled" yaml:"kerberosEnabled"`
	// The Private Endpoint ID for Key Vault, which is required when using customer-managed keys.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#key_vault_private_endpoint_id NetappVolume#key_vault_private_endpoint_id}
	KeyVaultPrivateEndpointId *string `field:"optional" json:"keyVaultPrivateEndpointId" yaml:"keyVaultPrivateEndpointId"`
	// Whether the volume is a large volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#large_volume_enabled NetappVolume#large_volume_enabled}
	LargeVolumeEnabled interface{} `field:"optional" json:"largeVolumeEnabled" yaml:"largeVolumeEnabled"`
	// Which network feature to use.
	//
	// This is a feature in public preview and for more information about it and how to register, refer to [Configure network features for an Azure NetApp Files volume](https://learn.microsoft.com/azure/azure-netapp-files/configure-network-features).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#network_features NetappVolume#network_features}
	NetworkFeatures *string `field:"optional" json:"networkFeatures" yaml:"networkFeatures"`
	// The target volume protocol expressed as a list.
	//
	// Protocol conversion between `NFSv3` and `NFSv4.1` and vice-versa is supported without recreating the volume, however export policy rules must be updated accordingly to avoid configuration drift (e.g., when converting from `NFSv3` to `NFSv4.1`, set `nfsv3_enabled = false` and `nfsv41_enabled = true` in export policy rules). Dual protocol scenario is supported for CIFS and NFSv3, for more information, refer to [Create a dual-protocol volume for Azure NetApp Files](https://learn.microsoft.com/azure/azure-netapp-files/create-volumes-dual-protocol) document.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#protocols NetappVolume#protocols}
	Protocols *[]*string `field:"optional" json:"protocols" yaml:"protocols"`
	// Volume security style. In a dual-protocol volume, if not provided, its value will be `ntfs`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#security_style NetappVolume#security_style}
	SecurityStyle *string `field:"optional" json:"securityStyle" yaml:"securityStyle"`
	// SMB3 encryption option should be used only for SMB/DualProtocol volumes. Using it for any other workloads is not supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#smb3_protocol_encryption_enabled NetappVolume#smb3_protocol_encryption_enabled}
	Smb3ProtocolEncryptionEnabled interface{} `field:"optional" json:"smb3ProtocolEncryptionEnabled" yaml:"smb3ProtocolEncryptionEnabled"`
	// Enable access based enumeration setting for SMB/Dual Protocol volume.
	//
	// When enabled, users who do not have permission to access a shared folder or file underneath it, do not see that shared resource displayed in their environment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#smb_access_based_enumeration_enabled NetappVolume#smb_access_based_enumeration_enabled}
	SmbAccessBasedEnumerationEnabled interface{} `field:"optional" json:"smbAccessBasedEnumerationEnabled" yaml:"smbAccessBasedEnumerationEnabled"`
	// Continuous availability option should be used only for SQL and FSLogix workloads.
	//
	// Using it for any other SMB workloads is not supported.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#smb_continuous_availability_enabled NetappVolume#smb_continuous_availability_enabled}
	SmbContinuousAvailabilityEnabled interface{} `field:"optional" json:"smbContinuousAvailabilityEnabled" yaml:"smbContinuousAvailabilityEnabled"`
	// Enable non browsable share setting for SMB/Dual Protocol volume. When enabled, it restricts windows clients to browse the share.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#smb_non_browsable_enabled NetappVolume#smb_non_browsable_enabled}
	SmbNonBrowsableEnabled interface{} `field:"optional" json:"smbNonBrowsableEnabled" yaml:"smbNonBrowsableEnabled"`
	// Whether the .snapshot (NFS clients) or ~snapshot (SMB clients) path of a volume is visible.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#snapshot_directory_visible NetappVolume#snapshot_directory_visible}
	SnapshotDirectoryVisible interface{} `field:"optional" json:"snapshotDirectoryVisible" yaml:"snapshotDirectoryVisible"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#tags NetappVolume#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// Throughput of this volume in Mibps.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#throughput_in_mibps NetappVolume#throughput_in_mibps}
	ThroughputInMibps *float64 `field:"optional" json:"throughputInMibps" yaml:"throughputInMibps"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#timeouts NetappVolume#timeouts}
	Timeouts *NetappVolumeTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The unix permissions for an NFS volume are accepted in a four-digit octal format.
	//
	// The first digit selects the set user ID (4), set group ID (2), and sticky bit (1) attributes. The second digit selects the permissions for the owner of the file: read (4), write (2), and execute (1). The third digit selects the permissions for users in the same group. The fourth digit selects the permissions for users not in the group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#unix_permissions NetappVolume#unix_permissions}
	UnixPermissions *string `field:"optional" json:"unixPermissions" yaml:"unixPermissions"`
	// The availability zone to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#zone NetappVolume#zone}
	Zone *string `field:"optional" json:"zone" yaml:"zone"`
}

