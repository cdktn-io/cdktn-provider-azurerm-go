// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorytriggercustomevent


type DataFactoryTriggerCustomEventPipeline struct {
	// The Data Factory Pipeline name that the trigger will act on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_trigger_custom_event#name DataFactoryTriggerCustomEvent#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Data Factory Pipeline parameters that the trigger will act on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_trigger_custom_event#parameters DataFactoryTriggerCustomEvent#parameters}
	Parameters *map[string]*string `field:"optional" json:"parameters" yaml:"parameters"`
}

