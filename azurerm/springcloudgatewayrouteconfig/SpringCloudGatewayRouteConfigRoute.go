// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package springcloudgatewayrouteconfig


type SpringCloudGatewayRouteConfigRoute struct {
	// The route processing order.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#order SpringCloudGatewayRouteConfig#order}
	Order *float64 `field:"required" json:"order" yaml:"order"`
	// The classification tags which will be applied to methods in the generated OpenAPI documentation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#classification_tags SpringCloudGatewayRouteConfig#classification_tags}
	ClassificationTags *[]*string `field:"optional" json:"classificationTags" yaml:"classificationTags"`
	// The description which will be applied to methods in the generated OpenAPI documentation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#description SpringCloudGatewayRouteConfig#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// A list of filters which are used to modify the request before sending it to the target endpoint, or the received response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#filters SpringCloudGatewayRouteConfig#filters}
	Filters *[]*string `field:"optional" json:"filters" yaml:"filters"`
	// A list of conditions to evaluate a route for each request.
	//
	// Each predicate may be evaluated against request headers and parameter values. All of the predicates associated with a route must evaluate to true for the route to be matched to the request.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#predicates SpringCloudGatewayRouteConfig#predicates}
	Predicates *[]*string `field:"optional" json:"predicates" yaml:"predicates"`
	// Whether to enable single sign-on validation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#sso_validation_enabled SpringCloudGatewayRouteConfig#sso_validation_enabled}
	SsoValidationEnabled interface{} `field:"optional" json:"ssoValidationEnabled" yaml:"ssoValidationEnabled"`
	// The title which will be applied to methods in the generated OpenAPI documentation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#title SpringCloudGatewayRouteConfig#title}
	Title *string `field:"optional" json:"title" yaml:"title"`
	// Whether to pass the currently authenticated user's identity token to the application service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#token_relay SpringCloudGatewayRouteConfig#token_relay}
	TokenRelay interface{} `field:"optional" json:"tokenRelay" yaml:"tokenRelay"`
	// The full URI which will override `appName`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/spring_cloud_gateway_route_config#uri SpringCloudGatewayRouteConfig#uri}
	Uri *string `field:"optional" json:"uri" yaml:"uri"`
}

