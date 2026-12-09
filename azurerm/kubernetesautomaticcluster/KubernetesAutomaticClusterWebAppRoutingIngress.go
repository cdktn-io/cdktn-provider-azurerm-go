// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetesautomaticcluster


type KubernetesAutomaticClusterWebAppRoutingIngress struct {
	// The ingress type for the default `NginxIngressController` custom resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_automatic_cluster#default_nginx_controller KubernetesAutomaticCluster#default_nginx_controller}
	DefaultNginxController *string `field:"optional" json:"defaultNginxController" yaml:"defaultNginxController"`
	// Resource IDs of the DNS zones to be associated with the Application Routing add-on.
	//
	// Public and private DNS zones can be in different Resource Groups, but all public DNS zones must be in the same Resource Group and all private DNS zones must be in the same Resource Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_automatic_cluster#dns_zone_ids KubernetesAutomaticCluster#dns_zone_ids}
	DnsZoneIds *[]*string `field:"optional" json:"dnsZoneIds" yaml:"dnsZoneIds"`
	// Enables Istio as a Gateway API implementation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_automatic_cluster#istio_enabled KubernetesAutomaticCluster#istio_enabled}
	IstioEnabled interface{} `field:"optional" json:"istioEnabled" yaml:"istioEnabled"`
}

