// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package nginxdeployment


type NginxDeploymentAutoScaleProfile struct {
	// The maximum number of NGINX capacity units for this NGINX Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#max_capacity NginxDeployment#max_capacity}
	MaxCapacity *float64 `field:"required" json:"maxCapacity" yaml:"maxCapacity"`
	// The minimum number of NGINX capacity units for this NGINX Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#min_capacity NginxDeployment#min_capacity}
	MinCapacity *float64 `field:"required" json:"minCapacity" yaml:"minCapacity"`
	// The name of the autoscaling profile.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#name NginxDeployment#name}
	Name *string `field:"required" json:"name" yaml:"name"`
}

