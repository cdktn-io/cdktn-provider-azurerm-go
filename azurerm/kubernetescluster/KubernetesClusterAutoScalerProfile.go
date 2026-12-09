// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterAutoScalerProfile struct {
	// Detect similar node groups and balance the number of nodes between them.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#balance_similar_node_groups KubernetesCluster#balance_similar_node_groups}
	BalanceSimilarNodeGroups interface{} `field:"optional" json:"balanceSimilarNodeGroups" yaml:"balanceSimilarNodeGroups"`
	// Whether DaemonSet pods will be gracefully terminated from empty nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#daemonset_eviction_for_empty_nodes_enabled KubernetesCluster#daemonset_eviction_for_empty_nodes_enabled}
	DaemonsetEvictionForEmptyNodesEnabled interface{} `field:"optional" json:"daemonsetEvictionForEmptyNodesEnabled" yaml:"daemonsetEvictionForEmptyNodesEnabled"`
	// Whether DaemonSet pods will be gracefully terminated from non-empty nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#daemonset_eviction_for_occupied_nodes_enabled KubernetesCluster#daemonset_eviction_for_occupied_nodes_enabled}
	DaemonsetEvictionForOccupiedNodesEnabled interface{} `field:"optional" json:"daemonsetEvictionForOccupiedNodesEnabled" yaml:"daemonsetEvictionForOccupiedNodesEnabled"`
	// Maximum number of empty nodes that can be deleted at the same time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#empty_bulk_delete_max KubernetesCluster#empty_bulk_delete_max}
	EmptyBulkDeleteMax *string `field:"optional" json:"emptyBulkDeleteMax" yaml:"emptyBulkDeleteMax"`
	// Expander to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#expander KubernetesCluster#expander}
	Expander *string `field:"optional" json:"expander" yaml:"expander"`
	// Whether DaemonSet pods will be ignored when calculating resource utilization for scale down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#ignore_daemonsets_utilization_enabled KubernetesCluster#ignore_daemonsets_utilization_enabled}
	IgnoreDaemonsetsUtilizationEnabled interface{} `field:"optional" json:"ignoreDaemonsetsUtilizationEnabled" yaml:"ignoreDaemonsetsUtilizationEnabled"`
	// Maximum number of seconds the cluster autoscaler waits for pod termination when trying to scale down a node.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#max_graceful_termination_sec KubernetesCluster#max_graceful_termination_sec}
	MaxGracefulTerminationSec *string `field:"optional" json:"maxGracefulTerminationSec" yaml:"maxGracefulTerminationSec"`
	// Maximum time the autoscaler waits for a node to be provisioned.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#max_node_provisioning_time KubernetesCluster#max_node_provisioning_time}
	MaxNodeProvisioningTime *string `field:"optional" json:"maxNodeProvisioningTime" yaml:"maxNodeProvisioningTime"`
	// Maximum Number of allowed unready nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#max_unready_nodes KubernetesCluster#max_unready_nodes}
	MaxUnreadyNodes *float64 `field:"optional" json:"maxUnreadyNodes" yaml:"maxUnreadyNodes"`
	// Maximum percentage of unready nodes the cluster autoscaler will stop if the percentage is exceeded.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#max_unready_percentage KubernetesCluster#max_unready_percentage}
	MaxUnreadyPercentage *float64 `field:"optional" json:"maxUnreadyPercentage" yaml:"maxUnreadyPercentage"`
	// For scenarios like burst/batch scale where you don't want CA to act before the kubernetes scheduler could schedule all the pods, you can tell CA to ignore unscheduled pods before they're a certain age.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#new_pod_scale_up_delay KubernetesCluster#new_pod_scale_up_delay}
	NewPodScaleUpDelay *string `field:"optional" json:"newPodScaleUpDelay" yaml:"newPodScaleUpDelay"`
	// How long after the scale up of AKS nodes the scale down evaluation resumes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_delay_after_add KubernetesCluster#scale_down_delay_after_add}
	ScaleDownDelayAfterAdd *string `field:"optional" json:"scaleDownDelayAfterAdd" yaml:"scaleDownDelayAfterAdd"`
	// How long after node deletion that scale down evaluation resumes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_delay_after_delete KubernetesCluster#scale_down_delay_after_delete}
	ScaleDownDelayAfterDelete *string `field:"optional" json:"scaleDownDelayAfterDelete" yaml:"scaleDownDelayAfterDelete"`
	// How long after scale down failure that scale down evaluation resumes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_delay_after_failure KubernetesCluster#scale_down_delay_after_failure}
	ScaleDownDelayAfterFailure *string `field:"optional" json:"scaleDownDelayAfterFailure" yaml:"scaleDownDelayAfterFailure"`
	// How long a node should be unneeded before it is eligible for scale down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_unneeded KubernetesCluster#scale_down_unneeded}
	ScaleDownUnneeded *string `field:"optional" json:"scaleDownUnneeded" yaml:"scaleDownUnneeded"`
	// How long an unready node should be unneeded before it is eligible for scale down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_unready KubernetesCluster#scale_down_unready}
	ScaleDownUnready *string `field:"optional" json:"scaleDownUnready" yaml:"scaleDownUnready"`
	// Node utilization level, defined as sum of requested resources divided by capacity, below which a node can be considered for scale down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scale_down_utilization_threshold KubernetesCluster#scale_down_utilization_threshold}
	ScaleDownUtilizationThreshold *string `field:"optional" json:"scaleDownUtilizationThreshold" yaml:"scaleDownUtilizationThreshold"`
	// How often the AKS Cluster should be re-evaluated for scale up/down.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#scan_interval KubernetesCluster#scan_interval}
	ScanInterval *string `field:"optional" json:"scanInterval" yaml:"scanInterval"`
	// If `true` cluster autoscaler will never delete nodes with pods with local storage, for example, EmptyDir or HostPath.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#skip_nodes_with_local_storage KubernetesCluster#skip_nodes_with_local_storage}
	SkipNodesWithLocalStorage interface{} `field:"optional" json:"skipNodesWithLocalStorage" yaml:"skipNodesWithLocalStorage"`
	// If `true` cluster autoscaler will never delete nodes with pods from kube-system (except for DaemonSet or mirror pods).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#skip_nodes_with_system_pods KubernetesCluster#skip_nodes_with_system_pods}
	SkipNodesWithSystemPods interface{} `field:"optional" json:"skipNodesWithSystemPods" yaml:"skipNodesWithSystemPods"`
}

