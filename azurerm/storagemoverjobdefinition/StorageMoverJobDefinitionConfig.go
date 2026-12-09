// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package storagemoverjobdefinition

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type StorageMoverJobDefinitionConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The strategy to use for copy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#copy_mode StorageMoverJobDefinition#copy_mode}
	CopyMode *string `field:"required" json:"copyMode" yaml:"copyMode"`
	// The name which should be used for this Storage Mover Job Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#name StorageMoverJobDefinition#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The name of the Storage Mover Source Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#source_name StorageMoverJobDefinition#source_name}
	SourceName *string `field:"required" json:"sourceName" yaml:"sourceName"`
	// The ID of the Storage Mover Project.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#storage_mover_project_id StorageMoverJobDefinition#storage_mover_project_id}
	StorageMoverProjectId *string `field:"required" json:"storageMoverProjectId" yaml:"storageMoverProjectId"`
	// The name of the Storage Mover Target Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#target_name StorageMoverJobDefinition#target_name}
	TargetName *string `field:"required" json:"targetName" yaml:"targetName"`
	// The name of the Storage Mover Agent to assign for new Job Runs of this Storage Mover Job Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#agent_name StorageMoverJobDefinition#agent_name}
	AgentName *string `field:"optional" json:"agentName" yaml:"agentName"`
	// A description for this Storage Mover Job Definition.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#description StorageMoverJobDefinition#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#id StorageMoverJobDefinition#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The sub path to use when reading from the Storage Mover Source Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#source_sub_path StorageMoverJobDefinition#source_sub_path}
	SourceSubPath *string `field:"optional" json:"sourceSubPath" yaml:"sourceSubPath"`
	// The sub path to use when writing to the Storage Mover Target Endpoint.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#target_sub_path StorageMoverJobDefinition#target_sub_path}
	TargetSubPath *string `field:"optional" json:"targetSubPath" yaml:"targetSubPath"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/storage_mover_job_definition#timeouts StorageMoverJobDefinition#timeouts}
	Timeouts *StorageMoverJobDefinitionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

