// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridtopic


type EventgridTopicInputMappingFields struct {
	// The data version of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#data_version EventgridTopic#data_version}
	DataVersion *string `field:"optional" json:"dataVersion" yaml:"dataVersion"`
	// The event time of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#event_time EventgridTopic#event_time}
	EventTime *string `field:"optional" json:"eventTime" yaml:"eventTime"`
	// The event type of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#event_type EventgridTopic#event_type}
	EventType *string `field:"optional" json:"eventType" yaml:"eventType"`
	// The ID of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#id EventgridTopic#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The subject of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#subject EventgridTopic#subject}
	Subject *string `field:"optional" json:"subject" yaml:"subject"`
	// The topic of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#topic EventgridTopic#topic}
	Topic *string `field:"optional" json:"topic" yaml:"topic"`
}

