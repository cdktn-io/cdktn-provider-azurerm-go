// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterWebAppRouting struct {
	// The list of the DNS Zone IDs in which DNS entries are created for applications deployed to the cluster when Web App Routing is enabled.
	//
	// If not using Bring-Your-Own DNS zones this property should be set to an empty list.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#dns_zone_ids KubernetesCluster#dns_zone_ids}
	DnsZoneIds *[]*string `field:"required" json:"dnsZoneIds" yaml:"dnsZoneIds"`
	// The ingress type for the default `NginxIngressController` custom resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#default_nginx_controller KubernetesCluster#default_nginx_controller}
	DefaultNginxController *string `field:"optional" json:"defaultNginxController" yaml:"defaultNginxController"`
}

