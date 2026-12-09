// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package nginxdeployment


type NginxDeploymentFrontendPublic struct {
	// A list of Public IP Resource IDs for this NGINX Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#ip_address NginxDeployment#ip_address}
	IpAddress *[]*string `field:"optional" json:"ipAddress" yaml:"ipAddress"`
}

