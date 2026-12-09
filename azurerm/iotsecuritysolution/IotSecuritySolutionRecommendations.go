// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iotsecuritysolution


type IotSecuritySolutionRecommendations struct {
	// Whether Principal Authentication is enabled for the ACR repository.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#acr_authentication IotSecuritySolution#acr_authentication}
	AcrAuthentication interface{} `field:"optional" json:"acrAuthentication" yaml:"acrAuthentication"`
	// Whether the agent sends underutilized messages is enabled.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#agent_send_unutilized_msg IotSecuritySolution#agent_send_unutilized_msg}
	AgentSendUnutilizedMsg interface{} `field:"optional" json:"agentSendUnutilizedMsg" yaml:"agentSendUnutilizedMsg"`
	// Whether to identify security related system configuration issues.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#baseline IotSecuritySolution#baseline}
	Baseline interface{} `field:"optional" json:"baseline" yaml:"baseline"`
	// Whether to optimize IoT Edge Hub memory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#edge_hub_mem_optimize IotSecuritySolution#edge_hub_mem_optimize}
	EdgeHubMemOptimize interface{} `field:"optional" json:"edgeHubMemOptimize" yaml:"edgeHubMemOptimize"`
	// Whether to configure logging for the IoT Edge module.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#edge_logging_option IotSecuritySolution#edge_logging_option}
	EdgeLoggingOption interface{} `field:"optional" json:"edgeLoggingOption" yaml:"edgeLoggingOption"`
	// Whether inconsistent module settings are enabled for SecurityGroup.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#inconsistent_module_settings IotSecuritySolution#inconsistent_module_settings}
	InconsistentModuleSettings interface{} `field:"optional" json:"inconsistentModuleSettings" yaml:"inconsistentModuleSettings"`
	// Whether to install the Azure IoT Security agent.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#install_agent IotSecuritySolution#install_agent}
	InstallAgent interface{} `field:"optional" json:"installAgent" yaml:"installAgent"`
	// Whether to add the default IP filter policy that denies all.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#ip_filter_deny_all IotSecuritySolution#ip_filter_deny_all}
	IpFilterDenyAll interface{} `field:"optional" json:"ipFilterDenyAll" yaml:"ipFilterDenyAll"`
	// Whether the IP filter rule's source allowable IP range is too large.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#ip_filter_permissive_rule IotSecuritySolution#ip_filter_permissive_rule}
	IpFilterPermissiveRule interface{} `field:"optional" json:"ipFilterPermissiveRule" yaml:"ipFilterPermissiveRule"`
	// Whether any ports are open on the device.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#open_ports IotSecuritySolution#open_ports}
	OpenPorts interface{} `field:"optional" json:"openPorts" yaml:"openPorts"`
	// Whether a Firewall Policy exists which allows necessary communication to/from the device.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#permissive_firewall_policy IotSecuritySolution#permissive_firewall_policy}
	PermissiveFirewallPolicy interface{} `field:"optional" json:"permissiveFirewallPolicy" yaml:"permissiveFirewallPolicy"`
	// Whether only necessary addresses or ports are allowed in.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#permissive_input_firewall_rules IotSecuritySolution#permissive_input_firewall_rules}
	PermissiveInputFirewallRules interface{} `field:"optional" json:"permissiveInputFirewallRules" yaml:"permissiveInputFirewallRules"`
	// Whether only necessary addresses or ports are allowed out.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#permissive_output_firewall_rules IotSecuritySolution#permissive_output_firewall_rules}
	PermissiveOutputFirewallRules interface{} `field:"optional" json:"permissiveOutputFirewallRules" yaml:"permissiveOutputFirewallRules"`
	// Whether high level permissions are necessary for the module.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#privileged_docker_options IotSecuritySolution#privileged_docker_options}
	PrivilegedDockerOptions interface{} `field:"optional" json:"privilegedDockerOptions" yaml:"privilegedDockerOptions"`
	// Whether any credentials are shared among devices.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#shared_credentials IotSecuritySolution#shared_credentials}
	SharedCredentials interface{} `field:"optional" json:"sharedCredentials" yaml:"sharedCredentials"`
	// Whether the TLS cypher suite needs to be updated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_solution#vulnerable_tls_cipher_suite IotSecuritySolution#vulnerable_tls_cipher_suite}
	VulnerableTlsCipherSuite interface{} `field:"optional" json:"vulnerableTlsCipherSuite" yaml:"vulnerableTlsCipherSuite"`
}

