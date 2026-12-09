// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package redhatopenshiftcluster


type RedhatOpenshiftClusterNetworkProfile struct {
	// The CIDR to use for pod IP addresses.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#pod_cidr RedhatOpenshiftCluster#pod_cidr}
	PodCidr *string `field:"required" json:"podCidr" yaml:"podCidr"`
	// The network range used by the OpenShift service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#service_cidr RedhatOpenshiftCluster#service_cidr}
	ServiceCidr *string `field:"required" json:"serviceCidr" yaml:"serviceCidr"`
	// load_balancer_profile block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#load_balancer_profile RedhatOpenshiftCluster#load_balancer_profile}
	LoadBalancerProfile *RedhatOpenshiftClusterNetworkProfileLoadBalancerProfile `field:"optional" json:"loadBalancerProfile" yaml:"loadBalancerProfile"`
	// The outbound (egress) routing method.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#outbound_type RedhatOpenshiftCluster#outbound_type}
	OutboundType *string `field:"optional" json:"outboundType" yaml:"outboundType"`
	// Whether a preconfigured Network Security Group is being used on the subnets.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#preconfigured_network_security_group_enabled RedhatOpenshiftCluster#preconfigured_network_security_group_enabled}
	PreconfiguredNetworkSecurityGroupEnabled interface{} `field:"optional" json:"preconfiguredNetworkSecurityGroupEnabled" yaml:"preconfiguredNetworkSecurityGroupEnabled"`
}

