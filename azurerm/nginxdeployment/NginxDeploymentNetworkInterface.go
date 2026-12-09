// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package nginxdeployment


type NginxDeploymentNetworkInterface struct {
	// The Subnet Resource ID for this NGINX Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#subnet_id NginxDeployment#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
}

