// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package kubernetescluster


type KubernetesClusterNetworkProfile struct {
	// Network plugin to use for networking.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#network_plugin KubernetesCluster#network_plugin}
	NetworkPlugin *string `field:"required" json:"networkPlugin" yaml:"networkPlugin"`
	// advanced_networking block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#advanced_networking KubernetesCluster#advanced_networking}
	AdvancedNetworking *KubernetesClusterNetworkProfileAdvancedNetworking `field:"optional" json:"advancedNetworking" yaml:"advancedNetworking"`
	// IP address within the Kubernetes service address range that will be used by cluster service discovery (kube-dns).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#dns_service_ip KubernetesCluster#dns_service_ip}
	DnsServiceIp *string `field:"optional" json:"dnsServiceIp" yaml:"dnsServiceIp"`
	// A list of IP versions the Kubernetes Cluster will use to assign IP addresses to its nodes and pods.
	//
	// `IPv4` must always be specified.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#ip_versions KubernetesCluster#ip_versions}
	IpVersions *[]*string `field:"optional" json:"ipVersions" yaml:"ipVersions"`
	// load_balancer_profile block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#load_balancer_profile KubernetesCluster#load_balancer_profile}
	LoadBalancerProfile *KubernetesClusterNetworkProfileLoadBalancerProfile `field:"optional" json:"loadBalancerProfile" yaml:"loadBalancerProfile"`
	// The SKU of the Load Balancer used for this Kubernetes Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#load_balancer_sku KubernetesCluster#load_balancer_sku}
	LoadBalancerSku *string `field:"optional" json:"loadBalancerSku" yaml:"loadBalancerSku"`
	// nat_gateway_profile block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#nat_gateway_profile KubernetesCluster#nat_gateway_profile}
	NatGatewayProfile *KubernetesClusterNetworkProfileNatGatewayProfile `field:"optional" json:"natGatewayProfile" yaml:"natGatewayProfile"`
	// The data plane used for building the Kubernetes network. Disabling this forces a new resource to be created.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#network_data_plane KubernetesCluster#network_data_plane}
	NetworkDataPlane *string `field:"optional" json:"networkDataPlane" yaml:"networkDataPlane"`
	// Network mode to be used with Azure CNI.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#network_mode KubernetesCluster#network_mode}
	NetworkMode *string `field:"optional" json:"networkMode" yaml:"networkMode"`
	// The network plugin mode used for building the Kubernetes network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#network_plugin_mode KubernetesCluster#network_plugin_mode}
	NetworkPluginMode *string `field:"optional" json:"networkPluginMode" yaml:"networkPluginMode"`
	// Sets up network policy to be used with Azure CNI.
	//
	// [Network policy allows us to control the traffic flow between pods](https://learn.microsoft.com/azure/aks/use-network-policies).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#network_policy KubernetesCluster#network_policy}
	NetworkPolicy *string `field:"optional" json:"networkPolicy" yaml:"networkPolicy"`
	// The outbound (egress) routing method which should be used for this Kubernetes Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#outbound_type KubernetesCluster#outbound_type}
	OutboundType *string `field:"optional" json:"outboundType" yaml:"outboundType"`
	// The CIDR to use for pod IP addresses.
	//
	// This field can only be set when `network_plugin` is set to `kubenet` or `network_plugin_mode` is set to `overlay`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#pod_cidr KubernetesCluster#pod_cidr}
	PodCidr *string `field:"optional" json:"podCidr" yaml:"podCidr"`
	// A list of CIDRs to use for pod IP addresses.
	//
	// For single-stack networking a single IPv4 CIDR is expected. For dual-stack networking an IPv4 and IPv6 CIDR are expected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#pod_cidrs KubernetesCluster#pod_cidrs}
	PodCidrs *[]*string `field:"optional" json:"podCidrs" yaml:"podCidrs"`
	// The Network Range used by the Kubernetes service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#service_cidr KubernetesCluster#service_cidr}
	ServiceCidr *string `field:"optional" json:"serviceCidr" yaml:"serviceCidr"`
	// A list of CIDRs to use for Kubernetes services.
	//
	// For single-stack networking a single IPv4 CIDR is expected. For dual-stack networking an IPv4 and IPv6 CIDR are expected.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/kubernetes_cluster#service_cidrs KubernetesCluster#service_cidrs}
	ServiceCidrs *[]*string `field:"optional" json:"serviceCidrs" yaml:"serviceCidrs"`
}

