// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterWorkloadAutoscalerProfile struct {
	// Whether KEDA Autoscaler can be used for workloads.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#keda_enabled KubernetesCluster#keda_enabled}
	KedaEnabled interface{} `field:"optional" json:"kedaEnabled" yaml:"kedaEnabled"`
	// Whether Vertical Pod Autoscaler should be enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#vertical_pod_autoscaler_enabled KubernetesCluster#vertical_pod_autoscaler_enabled}
	VerticalPodAutoscalerEnabled interface{} `field:"optional" json:"verticalPodAutoscalerEnabled" yaml:"verticalPodAutoscalerEnabled"`
}

