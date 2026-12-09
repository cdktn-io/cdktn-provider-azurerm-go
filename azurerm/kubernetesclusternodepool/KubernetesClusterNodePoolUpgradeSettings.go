// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesclusternodepool


type KubernetesClusterNodePoolUpgradeSettings struct {
	// The amount of time in minutes to wait on eviction of pods and graceful termination per node.
	//
	// This eviction wait time honours waiting on pod disruption budgets. If this time is exceeded, the upgrade fails. Unsetting this after configuring it will force a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_node_pool#drain_timeout_in_minutes KubernetesClusterNodePool#drain_timeout_in_minutes}
	DrainTimeoutInMinutes *float64 `field:"optional" json:"drainTimeoutInMinutes" yaml:"drainTimeoutInMinutes"`
	// The maximum number or percentage of nodes which will be added to the Node Pool size during an upgrade.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_node_pool#max_surge KubernetesClusterNodePool#max_surge}
	MaxSurge *string `field:"optional" json:"maxSurge" yaml:"maxSurge"`
	// The maximum number or percentage of nodes which can be unavailable during the upgrade.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_node_pool#max_unavailable KubernetesClusterNodePool#max_unavailable}
	MaxUnavailable *string `field:"optional" json:"maxUnavailable" yaml:"maxUnavailable"`
	// The amount of time in minutes to wait after draining a node and before reimaging and moving on to next node.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_node_pool#node_soak_duration_in_minutes KubernetesClusterNodePool#node_soak_duration_in_minutes}
	NodeSoakDurationInMinutes *float64 `field:"optional" json:"nodeSoakDurationInMinutes" yaml:"nodeSoakDurationInMinutes"`
	// The action when a node is undrainable during upgrade.
	//
	// Unsetting this after configuring it will force a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster_node_pool#undrainable_node_behavior KubernetesClusterNodePool#undrainable_node_behavior}
	UndrainableNodeBehavior *string `field:"optional" json:"undrainableNodeBehavior" yaml:"undrainableNodeBehavior"`
}

