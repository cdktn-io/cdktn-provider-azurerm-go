// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterWindowsProfile struct {
	// The Admin Password for Windows VMs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#admin_password KubernetesCluster#admin_password}
	AdminPassword *string `field:"required" json:"adminPassword" yaml:"adminPassword"`
	// The Admin Username for Windows VMs.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#admin_username KubernetesCluster#admin_username}
	AdminUsername *string `field:"required" json:"adminUsername" yaml:"adminUsername"`
	// gmsa block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#gmsa KubernetesCluster#gmsa}
	Gmsa *KubernetesClusterWindowsProfileGmsa `field:"optional" json:"gmsa" yaml:"gmsa"`
	// The type of on-premise license which should be used for Node Pool Windows Virtual Machine.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#license KubernetesCluster#license}
	License *string `field:"optional" json:"license" yaml:"license"`
}

