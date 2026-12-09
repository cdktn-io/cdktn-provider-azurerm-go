// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package nginxdeployment


type NginxDeploymentFrontendPrivate struct {
	// The method for allocating the private IP.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#allocation_method NginxDeployment#allocation_method}
	AllocationMethod *string `field:"required" json:"allocationMethod" yaml:"allocationMethod"`
	// The private IP Address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#ip_address NginxDeployment#ip_address}
	IpAddress *string `field:"required" json:"ipAddress" yaml:"ipAddress"`
	// The Subnet Resource ID for this NGINX Deployment.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/nginx_deployment#subnet_id NginxDeployment#subnet_id}
	SubnetId *string `field:"required" json:"subnetId" yaml:"subnetId"`
}

