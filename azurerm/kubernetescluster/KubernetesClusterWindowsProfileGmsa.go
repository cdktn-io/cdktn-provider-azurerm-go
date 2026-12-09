// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterWindowsProfileGmsa struct {
	// The DNS server for Windows gMSA.
	//
	// Set this to an empty string if you have configured the DNS server in the VNet which was used to create the managed cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#dns_server KubernetesCluster#dns_server}
	DnsServer *string `field:"required" json:"dnsServer" yaml:"dnsServer"`
	// The root domain name for Windows gMSA.
	//
	// Set this to an empty string if you have configured the DNS server in the VNet which was used to create the managed cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#root_domain KubernetesCluster#root_domain}
	RootDomain *string `field:"required" json:"rootDomain" yaml:"rootDomain"`
}

