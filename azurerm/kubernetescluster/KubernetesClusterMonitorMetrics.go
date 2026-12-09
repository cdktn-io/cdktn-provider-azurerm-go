// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterMonitorMetrics struct {
	// A comma-separated list of Kubernetes annotation keys that will be used in the resource's labels metric.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#annotations_allowed KubernetesCluster#annotations_allowed}
	AnnotationsAllowed *string `field:"optional" json:"annotationsAllowed" yaml:"annotationsAllowed"`
	// A Comma-separated list of additional Kubernetes label keys that will be used in the resource's labels metric.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#labels_allowed KubernetesCluster#labels_allowed}
	LabelsAllowed *string `field:"optional" json:"labelsAllowed" yaml:"labelsAllowed"`
}

