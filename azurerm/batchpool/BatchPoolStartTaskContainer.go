// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package batchpool


type BatchPoolStartTaskContainer struct {
	// The image to use to create the container in which the task will run.
	//
	// This is the full image reference, as would be specified to `docker pull`. If no tag is provided as part of the image name, the tag `:latest` is used as a default.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#image_name BatchPool#image_name}
	ImageName *string `field:"required" json:"imageName" yaml:"imageName"`
	// registry block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#registry BatchPool#registry}
	Registry interface{} `field:"optional" json:"registry" yaml:"registry"`
	// Additional options to the container create command.
	//
	// These additional options are supplied as arguments to the "docker create" command, in addition to those controlled by the Batch Service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#run_options BatchPool#run_options}
	RunOptions *string `field:"optional" json:"runOptions" yaml:"runOptions"`
	// A flag to indicate where the container task working directory is.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/batch_pool#working_directory BatchPool#working_directory}
	WorkingDirectory *string `field:"optional" json:"workingDirectory" yaml:"workingDirectory"`
}

