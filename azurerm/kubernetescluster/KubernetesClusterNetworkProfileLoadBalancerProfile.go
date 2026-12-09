// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterNetworkProfileLoadBalancerProfile struct {
	// The type of the managed inbound Load Balancer Backend Pool. See [the documentation](https://learn.microsoft.com/azure/aks/load-balancer-standard#change-the-inbound-pool-type) for more information.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#backend_pool_type KubernetesCluster#backend_pool_type}
	BackendPoolType *string `field:"optional" json:"backendPoolType" yaml:"backendPoolType"`
	// Desired outbound flow idle timeout in minutes for the cluster load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#idle_timeout_in_minutes KubernetesCluster#idle_timeout_in_minutes}
	IdleTimeoutInMinutes *float64 `field:"optional" json:"idleTimeoutInMinutes" yaml:"idleTimeoutInMinutes"`
	// Count of desired managed outbound IPs for the cluster load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#managed_outbound_ip_count KubernetesCluster#managed_outbound_ip_count}
	ManagedOutboundIpCount *float64 `field:"optional" json:"managedOutboundIpCount" yaml:"managedOutboundIpCount"`
	// The desired number of IPv6 outbound IPs created and managed by Azure for the cluster load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#managed_outbound_ipv6_count KubernetesCluster#managed_outbound_ipv6_count}
	ManagedOutboundIpv6Count *float64 `field:"optional" json:"managedOutboundIpv6Count" yaml:"managedOutboundIpv6Count"`
	// The ID of the Public IP Addresses which should be used for outbound communication for the cluster load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#outbound_ip_address_ids KubernetesCluster#outbound_ip_address_ids}
	OutboundIpAddressIds *[]*string `field:"optional" json:"outboundIpAddressIds" yaml:"outboundIpAddressIds"`
	// The ID of the outbound Public IP Address Prefixes which should be used for the cluster load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#outbound_ip_prefix_ids KubernetesCluster#outbound_ip_prefix_ids}
	OutboundIpPrefixIds *[]*string `field:"optional" json:"outboundIpPrefixIds" yaml:"outboundIpPrefixIds"`
	// Number of desired SNAT port for each VM in the clusters load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#outbound_ports_allocated KubernetesCluster#outbound_ports_allocated}
	OutboundPortsAllocated *float64 `field:"optional" json:"outboundPortsAllocated" yaml:"outboundPortsAllocated"`
}

