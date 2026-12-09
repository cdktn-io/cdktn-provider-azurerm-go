// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorytriggerblobevent


type DataFactoryTriggerBlobEventPipeline struct {
	// The Data Factory Pipeline name that the trigger will act on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_trigger_blob_event#name DataFactoryTriggerBlobEvent#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Data Factory Pipeline parameters that the trigger will act on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_trigger_blob_event#parameters DataFactoryTriggerBlobEvent#parameters}
	Parameters *map[string]*string `field:"optional" json:"parameters" yaml:"parameters"`
}

