// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package nginxdeployment


type NginxDeploymentWebApplicationFirewall struct {
	// Whether WAF is enabled/disabled for this NGINX Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#activation_state_enabled NginxDeployment#activation_state_enabled}
	ActivationStateEnabled interface{} `field:"required" json:"activationStateEnabled" yaml:"activationStateEnabled"`
}

