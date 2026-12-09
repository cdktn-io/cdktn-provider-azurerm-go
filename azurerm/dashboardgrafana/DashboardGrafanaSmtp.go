// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package dashboardgrafana


type DashboardGrafanaSmtp struct {
	// Address used when sending emails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#from_address DashboardGrafana#from_address}
	FromAddress *string `field:"required" json:"fromAddress" yaml:"fromAddress"`
	// SMTP server hostname with port, e.g. test.email.net:587.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#host DashboardGrafana#host}
	Host *string `field:"required" json:"host" yaml:"host"`
	// Password of SMTP authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#password DashboardGrafana#password}
	Password *string `field:"required" json:"password" yaml:"password"`
	// Whether to use TLS when connecting to SMTP server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#start_tls_policy DashboardGrafana#start_tls_policy}
	StartTlsPolicy *string `field:"required" json:"startTlsPolicy" yaml:"startTlsPolicy"`
	// User of SMTP authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#user DashboardGrafana#user}
	User *string `field:"required" json:"user" yaml:"user"`
	// Whether to enable the SMTP setting of the Grafana instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#enabled DashboardGrafana#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Name used when sending emails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#from_name DashboardGrafana#from_name}
	FromName *string `field:"optional" json:"fromName" yaml:"fromName"`
	// Whether to verify SSL for SMTP server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dashboard_grafana#verification_skip_enabled DashboardGrafana#verification_skip_enabled}
	VerificationSkipEnabled interface{} `field:"optional" json:"verificationSkipEnabled" yaml:"verificationSkipEnabled"`
}

