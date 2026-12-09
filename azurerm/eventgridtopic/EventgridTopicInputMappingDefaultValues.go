// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventgridtopic


type EventgridTopicInputMappingDefaultValues struct {
	// The default data version of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#data_version EventgridTopic#data_version}
	DataVersion *string `field:"optional" json:"dataVersion" yaml:"dataVersion"`
	// The default event type of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#event_type EventgridTopic#event_type}
	EventType *string `field:"optional" json:"eventType" yaml:"eventType"`
	// The default subject of the EventGrid Event to associate with the domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventgrid_topic#subject EventgridTopic#subject}
	Subject *string `field:"optional" json:"subject" yaml:"subject"`
}

