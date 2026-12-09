// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerapp


type ContainerAppIngressCors struct {
	// The list of origins that are allowed to make cross-origin calls.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#allowed_origins ContainerApp#allowed_origins}
	AllowedOrigins *[]*string `field:"required" json:"allowedOrigins" yaml:"allowedOrigins"`
	// Whether user credentials are allowed in the cross-origin request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#allow_credentials_enabled ContainerApp#allow_credentials_enabled}
	AllowCredentialsEnabled interface{} `field:"optional" json:"allowCredentialsEnabled" yaml:"allowCredentialsEnabled"`
	// The list of request headers that are permitted in the actual request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#allowed_headers ContainerApp#allowed_headers}
	AllowedHeaders *[]*string `field:"optional" json:"allowedHeaders" yaml:"allowedHeaders"`
	// The list of HTTP methods that are allowed when accessing the resource in a cross-origin request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#allowed_methods ContainerApp#allowed_methods}
	AllowedMethods *[]*string `field:"optional" json:"allowedMethods" yaml:"allowedMethods"`
	// The list of headers exposed to the browser in the response to a cross-origin request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#exposed_headers ContainerApp#exposed_headers}
	ExposedHeaders *[]*string `field:"optional" json:"exposedHeaders" yaml:"exposedHeaders"`
	// The number of seconds that the browser can cache the results of a preflight request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#max_age_in_seconds ContainerApp#max_age_in_seconds}
	MaxAgeInSeconds *float64 `field:"optional" json:"maxAgeInSeconds" yaml:"maxAgeInSeconds"`
}

