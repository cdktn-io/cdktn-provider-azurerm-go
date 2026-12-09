// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package networkmanagerverifierworkspacereachabilityanalysisintent


type NetworkManagerVerifierWorkspaceReachabilityAnalysisIntentIpTraffic struct {
	// A list of IPv4 or IPv6 addresses or ranges using CIDR notation of the source you want to verify.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_verifier_workspace_reachability_analysis_intent#destination_ips NetworkManagerVerifierWorkspaceReachabilityAnalysisIntent#destination_ips}
	DestinationIps *[]*string `field:"required" json:"destinationIps" yaml:"destinationIps"`
	// A list of ports or ranges of the destination you want to verify. To specify any port, use `["*"]`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_verifier_workspace_reachability_analysis_intent#destination_ports NetworkManagerVerifierWorkspaceReachabilityAnalysisIntent#destination_ports}
	DestinationPorts *[]*string `field:"required" json:"destinationPorts" yaml:"destinationPorts"`
	// A list of network protocols.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_verifier_workspace_reachability_analysis_intent#protocols NetworkManagerVerifierWorkspaceReachabilityAnalysisIntent#protocols}
	Protocols *[]*string `field:"required" json:"protocols" yaml:"protocols"`
	// A list of IPv4 or IPv6 addresses or ranges using CIDR notation of the source you want to verify.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_verifier_workspace_reachability_analysis_intent#source_ips NetworkManagerVerifierWorkspaceReachabilityAnalysisIntent#source_ips}
	SourceIps *[]*string `field:"required" json:"sourceIps" yaml:"sourceIps"`
	// A list of ports or ranges of the source you want to verify. To specify any port, use `["*"]`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/network_manager_verifier_workspace_reachability_analysis_intent#source_ports NetworkManagerVerifierWorkspaceReachabilityAnalysisIntent#source_ports}
	SourcePorts *[]*string `field:"required" json:"sourcePorts" yaml:"sourcePorts"`
}

