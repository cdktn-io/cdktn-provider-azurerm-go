// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package applicationgateway


type ApplicationGatewayHttpListener struct {
	// The Name of the Frontend IP Configuration used for this HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#frontend_ip_configuration_name ApplicationGateway#frontend_ip_configuration_name}
	FrontendIpConfigurationName *string `field:"required" json:"frontendIpConfigurationName" yaml:"frontendIpConfigurationName"`
	// The name of the Frontend Port to use for this HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#frontend_port_name ApplicationGateway#frontend_port_name}
	FrontendPortName *string `field:"required" json:"frontendPortName" yaml:"frontendPortName"`
	// The Name of the HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#name ApplicationGateway#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Protocol to use for this HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#protocol ApplicationGateway#protocol}
	Protocol *string `field:"required" json:"protocol" yaml:"protocol"`
	// custom_error_configuration block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#custom_error_configuration ApplicationGateway#custom_error_configuration}
	CustomErrorConfiguration interface{} `field:"optional" json:"customErrorConfiguration" yaml:"customErrorConfiguration"`
	// The ID of the Web Application Firewall Policy which should be used for this HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#firewall_policy_id ApplicationGateway#firewall_policy_id}
	FirewallPolicyId *string `field:"optional" json:"firewallPolicyId" yaml:"firewallPolicyId"`
	// The Hostname which should be used for this HTTP Listener. Setting this value changes Listener Type to 'Multi site'.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#host_name ApplicationGateway#host_name}
	HostName *string `field:"optional" json:"hostName" yaml:"hostName"`
	// A list of Hostnames which should be used for this HTTP Listener. It allows special wildcard characters.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#host_names ApplicationGateway#host_names}
	HostNames *[]*string `field:"optional" json:"hostNames" yaml:"hostNames"`
	// Whether Server Name Indication should be required.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#require_sni ApplicationGateway#require_sni}
	RequireSni interface{} `field:"optional" json:"requireSni" yaml:"requireSni"`
	// The name of the associated SSL Certificate which should be used for this HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#ssl_certificate_name ApplicationGateway#ssl_certificate_name}
	SslCertificateName *string `field:"optional" json:"sslCertificateName" yaml:"sslCertificateName"`
	// The name of the associated SSL Profile which should be used for this HTTP Listener.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/application_gateway#ssl_profile_name ApplicationGateway#ssl_profile_name}
	SslProfileName *string `field:"optional" json:"sslProfileName" yaml:"sslProfileName"`
}

