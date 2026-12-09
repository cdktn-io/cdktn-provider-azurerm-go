// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterDefaultNodePool struct {
	// The name which should be used for the default Kubernetes Node Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#name KubernetesCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Whether [the Kubernetes Auto Scaler](https://learn.microsoft.com/azure/aks/cluster-autoscaler) should be enabled for this Node Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#auto_scaling_enabled KubernetesCluster#auto_scaling_enabled}
	AutoScalingEnabled interface{} `field:"optional" json:"autoScalingEnabled" yaml:"autoScalingEnabled"`
	// The ID of the Capacity Reservation Group within which this AKS Cluster should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#capacity_reservation_group_id KubernetesCluster#capacity_reservation_group_id}
	CapacityReservationGroupId *string `field:"optional" json:"capacityReservationGroupId" yaml:"capacityReservationGroupId"`
	// Whether the nodes in this Node Pool should have Federal Information Processing Standard enabled.
	//
	// `temporary_name_for_rotation` must be specified when changing this block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#fips_enabled KubernetesCluster#fips_enabled}
	FipsEnabled interface{} `field:"optional" json:"fipsEnabled" yaml:"fipsEnabled"`
	// The driver type for GPU nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#gpu_driver KubernetesCluster#gpu_driver}
	GpuDriver *string `field:"optional" json:"gpuDriver" yaml:"gpuDriver"`
	// The GPU MIG instance profile for supported GPU VM SKU.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#gpu_instance KubernetesCluster#gpu_instance}
	GpuInstance *string `field:"optional" json:"gpuInstance" yaml:"gpuInstance"`
	// Whether the nodes in the Default Node Pool should have host encryption enabled.
	//
	// `temporary_name_for_rotation` must be specified when changing this property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#host_encryption_enabled KubernetesCluster#host_encryption_enabled}
	HostEncryptionEnabled interface{} `field:"optional" json:"hostEncryptionEnabled" yaml:"hostEncryptionEnabled"`
	// The ID of the Host Group within which this AKS Cluster should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#host_group_id KubernetesCluster#host_group_id}
	HostGroupId *string `field:"optional" json:"hostGroupId" yaml:"hostGroupId"`
	// kubelet_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#kubelet_config KubernetesCluster#kubelet_config}
	KubeletConfig *KubernetesClusterDefaultNodePoolKubeletConfig `field:"optional" json:"kubeletConfig" yaml:"kubeletConfig"`
	// The type of disk used by kubelet. `temporary_name_for_rotation` must be specified when changing this block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#kubelet_disk_type KubernetesCluster#kubelet_disk_type}
	KubeletDiskType *string `field:"optional" json:"kubeletDiskType" yaml:"kubeletDiskType"`
	// linux_os_config block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#linux_os_config KubernetesCluster#linux_os_config}
	LinuxOsConfig *KubernetesClusterDefaultNodePoolLinuxOsConfig `field:"optional" json:"linuxOsConfig" yaml:"linuxOsConfig"`
	// The maximum number of nodes which should exist in this Node Pool.
	//
	// If specified this must be between `1` and `1000`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#max_count KubernetesCluster#max_count}
	MaxCount *float64 `field:"optional" json:"maxCount" yaml:"maxCount"`
	// The maximum number of pods that can run on each agent. `temporary_name_for_rotation` must be specified when changing this property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#max_pods KubernetesCluster#max_pods}
	MaxPods *float64 `field:"optional" json:"maxPods" yaml:"maxPods"`
	// The minimum number of nodes which should exist in this Node Pool.
	//
	// If specified this must be between `1` and `1000`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#min_count KubernetesCluster#min_count}
	MinCount *float64 `field:"optional" json:"minCount" yaml:"minCount"`
	// The initial number of nodes which should exist in this Node Pool.
	//
	// If specified this must be between `1` and `1000` and between `min_count` and `max_count`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#node_count KubernetesCluster#node_count}
	NodeCount *float64 `field:"optional" json:"nodeCount" yaml:"nodeCount"`
	// A map of Kubernetes labels which should be applied to nodes in the Default Node Pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#node_labels KubernetesCluster#node_labels}
	NodeLabels *map[string]*string `field:"optional" json:"nodeLabels" yaml:"nodeLabels"`
	// node_network_profile block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#node_network_profile KubernetesCluster#node_network_profile}
	NodeNetworkProfile *KubernetesClusterDefaultNodePoolNodeNetworkProfile `field:"optional" json:"nodeNetworkProfile" yaml:"nodeNetworkProfile"`
	// Whether nodes in this Node Pool should have a Public IP Address.
	//
	// `temporary_name_for_rotation` must be specified when changing this property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#node_public_ip_enabled KubernetesCluster#node_public_ip_enabled}
	NodePublicIpEnabled interface{} `field:"optional" json:"nodePublicIpEnabled" yaml:"nodePublicIpEnabled"`
	// Resource ID for the Public IP Addresses Prefix for the nodes in this Node Pool. `node_public_ip_enabled` should be `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#node_public_ip_prefix_id KubernetesCluster#node_public_ip_prefix_id}
	NodePublicIpPrefixId *string `field:"optional" json:"nodePublicIpPrefixId" yaml:"nodePublicIpPrefixId"`
	// Enabling this option will taint default node pool with `CriticalAddonsOnly=true:NoSchedule` taint. `temporary_name_for_rotation` must be specified when changing this property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#only_critical_addons_enabled KubernetesCluster#only_critical_addons_enabled}
	OnlyCriticalAddonsEnabled interface{} `field:"optional" json:"onlyCriticalAddonsEnabled" yaml:"onlyCriticalAddonsEnabled"`
	// Version of Kubernetes used for the Agents.
	//
	// If not specified, the default node pool will be created with the version specified by `kubernetes_version`. If both are unspecified, the latest recommended version will be used at provisioning time (but won't auto-upgrade). AKS does not require an exact patch version to be specified, minor version aliases such as `1.22` are also supported. - The minor version's latest GA patch is automatically chosen in that case. More details can be found in [the documentation](https://learn.microsoft.com/azure/aks/supported-kubernetes-versions?tabs=azure-cli#alias-minor-version).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#orchestrator_version KubernetesCluster#orchestrator_version}
	OrchestratorVersion *string `field:"optional" json:"orchestratorVersion" yaml:"orchestratorVersion"`
	// The size of the OS Disk which should be used for each agent in the Node Pool.
	//
	// `temporary_name_for_rotation` must be specified when attempting a change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#os_disk_size_gb KubernetesCluster#os_disk_size_gb}
	OsDiskSizeGb *float64 `field:"optional" json:"osDiskSizeGb" yaml:"osDiskSizeGb"`
	// The type of disk which should be used for the Operating System.
	//
	// `temporary_name_for_rotation` must be specified when attempting a change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#os_disk_type KubernetesCluster#os_disk_type}
	OsDiskType *string `field:"optional" json:"osDiskType" yaml:"osDiskType"`
	// The OS SKU used by the agent pool.
	//
	// If not specified, changing between `AzureLinux` and `Ubuntu` does not replace the resource; otherwise `temporary_name_for_rotation` must be specified when attempting a change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#os_sku KubernetesCluster#os_sku}
	OsSku *string `field:"optional" json:"osSku" yaml:"osSku"`
	// The ID of the Subnet where the pods in the default Node Pool should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#pod_subnet_id KubernetesCluster#pod_subnet_id}
	PodSubnetId *string `field:"optional" json:"podSubnetId" yaml:"podSubnetId"`
	// The ID of the Proximity Placement Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#proximity_placement_group_id KubernetesCluster#proximity_placement_group_id}
	ProximityPlacementGroupId *string `field:"optional" json:"proximityPlacementGroupId" yaml:"proximityPlacementGroupId"`
	// The autoscaling behaviour of the Kubernetes Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_mode KubernetesCluster#scale_down_mode}
	ScaleDownMode *string `field:"optional" json:"scaleDownMode" yaml:"scaleDownMode"`
	// security block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#security KubernetesCluster#security}
	Security *KubernetesClusterDefaultNodePoolSecurity `field:"optional" json:"security" yaml:"security"`
	// The ID of the Snapshot which should be used to create this default Node Pool.
	//
	// `temporary_name_for_rotation` must be specified when changing this property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#snapshot_id KubernetesCluster#snapshot_id}
	SnapshotId *string `field:"optional" json:"snapshotId" yaml:"snapshotId"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#tags KubernetesCluster#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// The name of the temporary node pool used to cycle the default node pool for VM resizing.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#temporary_name_for_rotation KubernetesCluster#temporary_name_for_rotation}
	TemporaryNameForRotation *string `field:"optional" json:"temporaryNameForRotation" yaml:"temporaryNameForRotation"`
	// The type of Node Pool which should be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#type KubernetesCluster#type}
	Type *string `field:"optional" json:"type" yaml:"type"`
	// Used to specify whether the UltraSSD is enabled in the Default Node Pool.
	//
	// See [the documentation](https://learn.microsoft.com/azure/aks/use-ultra-disks) for more information. `temporary_name_for_rotation` must be specified when attempting a change.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#ultra_ssd_enabled KubernetesCluster#ultra_ssd_enabled}
	UltraSsdEnabled interface{} `field:"optional" json:"ultraSsdEnabled" yaml:"ultraSsdEnabled"`
	// upgrade_settings block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#upgrade_settings KubernetesCluster#upgrade_settings}
	UpgradeSettings *KubernetesClusterDefaultNodePoolUpgradeSettings `field:"optional" json:"upgradeSettings" yaml:"upgradeSettings"`
	// The size of the Virtual Machine, such as `Standard_DS2_v2`. `temporary_name_for_rotation` must be specified when attempting a resize.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#vm_size KubernetesCluster#vm_size}
	VmSize *string `field:"optional" json:"vmSize" yaml:"vmSize"`
	// The ID of a Subnet where the Kubernetes Node Pool should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#vnet_subnet_id KubernetesCluster#vnet_subnet_id}
	VnetSubnetId *string `field:"optional" json:"vnetSubnetId" yaml:"vnetSubnetId"`
	// The workload runtime used by the node pool.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#workload_runtime KubernetesCluster#workload_runtime}
	WorkloadRuntime *string `field:"optional" json:"workloadRuntime" yaml:"workloadRuntime"`
	// A set of availability zones to deploy to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#zones KubernetesCluster#zones}
	Zones *[]*string `field:"optional" json:"zones" yaml:"zones"`
}

