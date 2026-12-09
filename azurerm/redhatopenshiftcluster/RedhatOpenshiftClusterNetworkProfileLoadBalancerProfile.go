// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package redhatopenshiftcluster


type RedhatOpenshiftClusterNetworkProfileLoadBalancerProfile struct {
	// The desired number of managed outbound public IP addresses created and assigned to the cluster's outbound load balancer.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/redhat_openshift_cluster#managed_outbound_ip_count RedhatOpenshiftCluster#managed_outbound_ip_count}
	ManagedOutboundIpCount *float64 `field:"required" json:"managedOutboundIpCount" yaml:"managedOutboundIpCount"`
}

