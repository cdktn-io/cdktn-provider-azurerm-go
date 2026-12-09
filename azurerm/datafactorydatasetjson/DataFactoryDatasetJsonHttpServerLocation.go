// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorydatasetjson


type DataFactoryDatasetJsonHttpServerLocation struct {
	// The filename of the file on the web server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_json#filename DataFactoryDatasetJson#filename}
	Filename *string `field:"required" json:"filename" yaml:"filename"`
	// The folder path to the file on the web server.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_json#path DataFactoryDatasetJson#path}
	Path *string `field:"required" json:"path" yaml:"path"`
	// The base URL to the web server hosting the file.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_json#relative_url DataFactoryDatasetJson#relative_url}
	RelativeUrl *string `field:"required" json:"relativeUrl" yaml:"relativeUrl"`
	// Whether the `filename` is using dynamic expression, function or system variables.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_json#dynamic_filename_enabled DataFactoryDatasetJson#dynamic_filename_enabled}
	DynamicFilenameEnabled interface{} `field:"optional" json:"dynamicFilenameEnabled" yaml:"dynamicFilenameEnabled"`
	// Whether the `path` is using dynamic expression, function or system variables.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_dataset_json#dynamic_path_enabled DataFactoryDatasetJson#dynamic_path_enabled}
	DynamicPathEnabled interface{} `field:"optional" json:"dynamicPathEnabled" yaml:"dynamicPathEnabled"`
}

