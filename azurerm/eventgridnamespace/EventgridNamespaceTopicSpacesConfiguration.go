// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridnamespace


type EventgridNamespaceTopicSpacesConfiguration struct {
	// A list of alternative sources for the client authentication name from the client certificate.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#alternative_authentication_name_source EventgridNamespace#alternative_authentication_name_source}
	AlternativeAuthenticationNameSource *[]*string `field:"optional" json:"alternativeAuthenticationNameSource" yaml:"alternativeAuthenticationNameSource"`
	// dynamic_routing_enrichment block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#dynamic_routing_enrichment EventgridNamespace#dynamic_routing_enrichment}
	DynamicRoutingEnrichment interface{} `field:"optional" json:"dynamicRoutingEnrichment" yaml:"dynamicRoutingEnrichment"`
	// The maximum number of client sessions per authentication name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#maximum_client_sessions_per_authentication_name EventgridNamespace#maximum_client_sessions_per_authentication_name}
	MaximumClientSessionsPerAuthenticationName *float64 `field:"optional" json:"maximumClientSessionsPerAuthenticationName" yaml:"maximumClientSessionsPerAuthenticationName"`
	// The maximum session expiry interval allowed for all MQTT clients connecting to the Event Grid namespace.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#maximum_session_expiry_in_hours EventgridNamespace#maximum_session_expiry_in_hours}
	MaximumSessionExpiryInHours *float64 `field:"optional" json:"maximumSessionExpiryInHours" yaml:"maximumSessionExpiryInHours"`
	// The Event Grid topic resource ID to route messages to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#route_topic_id EventgridNamespace#route_topic_id}
	RouteTopicId *string `field:"optional" json:"routeTopicId" yaml:"routeTopicId"`
	// static_routing_enrichment block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_namespace#static_routing_enrichment EventgridNamespace#static_routing_enrichment}
	StaticRoutingEnrichment interface{} `field:"optional" json:"staticRoutingEnrichment" yaml:"staticRoutingEnrichment"`
}

