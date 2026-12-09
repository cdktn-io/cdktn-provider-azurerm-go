// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package galleryapplicationversion

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type GalleryApplicationVersionConfig struct {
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
	// The ID of the Gallery Application.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#gallery_application_id GalleryApplicationVersion#gallery_application_id}
	GalleryApplicationId *string `field:"required" json:"galleryApplicationId" yaml:"galleryApplicationId"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#location GalleryApplicationVersion#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// manage_action block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#manage_action GalleryApplicationVersion#manage_action}
	ManageAction *GalleryApplicationVersionManageAction `field:"required" json:"manageAction" yaml:"manageAction"`
	// The version name of the Gallery Application Version, such as `1.0.0`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#name GalleryApplicationVersion#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// source block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#source GalleryApplicationVersion#source}
	Source *GalleryApplicationVersionSource `field:"required" json:"source" yaml:"source"`
	// target_region block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#target_region GalleryApplicationVersion#target_region}
	TargetRegion interface{} `field:"required" json:"targetRegion" yaml:"targetRegion"`
	// The name of the config file on the VM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#config_file GalleryApplicationVersion#config_file}
	ConfigFile *string `field:"optional" json:"configFile" yaml:"configFile"`
	// Whether the Gallery Application should report health.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#enable_health_check GalleryApplicationVersion#enable_health_check}
	EnableHealthCheck interface{} `field:"optional" json:"enableHealthCheck" yaml:"enableHealthCheck"`
	// The end of life date in RFC3339 format of the Gallery Application Version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#end_of_life_date GalleryApplicationVersion#end_of_life_date}
	EndOfLifeDate *string `field:"optional" json:"endOfLifeDate" yaml:"endOfLifeDate"`
	// Whether the Gallery Application Version should be excluded from the `latest` filter.
	//
	// If set to `true` this Gallery Application Version won't be returned for the `latest` version.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#exclude_from_latest GalleryApplicationVersion#exclude_from_latest}
	ExcludeFromLatest interface{} `field:"optional" json:"excludeFromLatest" yaml:"excludeFromLatest"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#id GalleryApplicationVersion#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The name of the package file on the VM.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#package_file GalleryApplicationVersion#package_file}
	PackageFile *string `field:"optional" json:"packageFile" yaml:"packageFile"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#tags GalleryApplicationVersion#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/gallery_application_version#timeouts GalleryApplicationVersion#timeouts}
	Timeouts *GalleryApplicationVersionTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

