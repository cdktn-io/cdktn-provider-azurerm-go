// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sharedimage

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type SharedImageConfig struct {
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
	// The name of the Shared Image Gallery in which this Shared Image should exist.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#gallery_name SharedImage#gallery_name}
	GalleryName *string `field:"required" json:"galleryName" yaml:"galleryName"`
	// identifier block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#identifier SharedImage#identifier}
	Identifier *SharedImageIdentifier `field:"required" json:"identifier" yaml:"identifier"`
	// The Azure Region in which to provision the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#location SharedImage#location}
	Location *string `field:"required" json:"location" yaml:"location"`
	// The name of the Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#name SharedImage#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The type of Operating System present in this Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#os_type SharedImage#os_type}
	OsType *string `field:"required" json:"osType" yaml:"osType"`
	// The name of the resource group in which to create the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#resource_group_name SharedImage#resource_group_name}
	ResourceGroupName *string `field:"required" json:"resourceGroupName" yaml:"resourceGroupName"`
	// Whether the Shared Image supports Accelerated Network.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#accelerated_network_support_enabled SharedImage#accelerated_network_support_enabled}
	AcceleratedNetworkSupportEnabled interface{} `field:"optional" json:"acceleratedNetworkSupportEnabled" yaml:"acceleratedNetworkSupportEnabled"`
	// CPU architecture supported by an OS.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#architecture SharedImage#architecture}
	Architecture *string `field:"optional" json:"architecture" yaml:"architecture"`
	// Whether Confidential Virtual Machines enabled.
	//
	// It will enable all the features of trusted, with higher confidentiality features for isolate machines or encrypted data. Available for Gen2 machines.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#confidential_vm_enabled SharedImage#confidential_vm_enabled}
	ConfidentialVmEnabled interface{} `field:"optional" json:"confidentialVmEnabled" yaml:"confidentialVmEnabled"`
	// Whether supports creation of both Confidential Virtual Machines and Gen2 Virtual Machines with standard security from a compatible Gen2 OS disk VHD or Gen2 Managed image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#confidential_vm_supported SharedImage#confidential_vm_supported}
	ConfidentialVmSupported interface{} `field:"optional" json:"confidentialVmSupported" yaml:"confidentialVmSupported"`
	// A description of this Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#description SharedImage#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Whether the Shared Image supports NVMe disks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#disk_controller_type_nvme_enabled SharedImage#disk_controller_type_nvme_enabled}
	DiskControllerTypeNvmeEnabled interface{} `field:"optional" json:"diskControllerTypeNvmeEnabled" yaml:"diskControllerTypeNvmeEnabled"`
	// One or more Disk Types not allowed for the Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#disk_types_not_allowed SharedImage#disk_types_not_allowed}
	DiskTypesNotAllowed *[]*string `field:"optional" json:"diskTypesNotAllowed" yaml:"diskTypesNotAllowed"`
	// The end of life date in RFC3339 format of the Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#end_of_life_date SharedImage#end_of_life_date}
	EndOfLifeDate *string `field:"optional" json:"endOfLifeDate" yaml:"endOfLifeDate"`
	// The End User Licence Agreement for the Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#eula SharedImage#eula}
	Eula *string `field:"optional" json:"eula" yaml:"eula"`
	// Whether the Shared Image supports hibernation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#hibernation_enabled SharedImage#hibernation_enabled}
	HibernationEnabled interface{} `field:"optional" json:"hibernationEnabled" yaml:"hibernationEnabled"`
	// The generation of HyperV that the Virtual Machine used to create the Shared Image is based on.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#hyper_v_generation SharedImage#hyper_v_generation}
	HyperVGeneration *string `field:"optional" json:"hyperVGeneration" yaml:"hyperVGeneration"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#id SharedImage#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// Maximum memory in GB recommended for the Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#max_recommended_memory_in_gb SharedImage#max_recommended_memory_in_gb}
	MaxRecommendedMemoryInGb *float64 `field:"optional" json:"maxRecommendedMemoryInGb" yaml:"maxRecommendedMemoryInGb"`
	// Maximum count of vCPUs recommended for the Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#max_recommended_vcpu_count SharedImage#max_recommended_vcpu_count}
	MaxRecommendedVcpuCount *float64 `field:"optional" json:"maxRecommendedVcpuCount" yaml:"maxRecommendedVcpuCount"`
	// Minimum memory in GB recommended for the Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#min_recommended_memory_in_gb SharedImage#min_recommended_memory_in_gb}
	MinRecommendedMemoryInGb *float64 `field:"optional" json:"minRecommendedMemoryInGb" yaml:"minRecommendedMemoryInGb"`
	// Minimum count of vCPUs recommended for the Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#min_recommended_vcpu_count SharedImage#min_recommended_vcpu_count}
	MinRecommendedVcpuCount *float64 `field:"optional" json:"minRecommendedVcpuCount" yaml:"minRecommendedVcpuCount"`
	// The URI containing the Privacy Statement associated with this Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#privacy_statement_uri SharedImage#privacy_statement_uri}
	PrivacyStatementUri *string `field:"optional" json:"privacyStatementUri" yaml:"privacyStatementUri"`
	// purchase_plan block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#purchase_plan SharedImage#purchase_plan}
	PurchasePlan *SharedImagePurchasePlan `field:"optional" json:"purchasePlan" yaml:"purchasePlan"`
	// The URI containing the Release Notes associated with this Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#release_note_uri SharedImage#release_note_uri}
	ReleaseNoteUri *string `field:"optional" json:"releaseNoteUri" yaml:"releaseNoteUri"`
	// Whether the Operating System used inside this Image has been specialized (for example, `sysprep` on Windows has been run).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#specialized SharedImage#specialized}
	Specialized interface{} `field:"optional" json:"specialized" yaml:"specialized"`
	// A mapping of tags which should be assigned to the resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#tags SharedImage#tags}
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#timeouts SharedImage#timeouts}
	Timeouts *SharedImageTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// Whether Trusted Launch has to be enabled for the Virtual Machine created from the Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#trusted_launch_enabled SharedImage#trusted_launch_enabled}
	TrustedLaunchEnabled interface{} `field:"optional" json:"trustedLaunchEnabled" yaml:"trustedLaunchEnabled"`
	// Whether supports creation of both Trusted Launch Virtual Machines and Gen2 Virtual Machines with standard security created from the Shared Image.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/shared_image#trusted_launch_supported SharedImage#trusted_launch_supported}
	TrustedLaunchSupported interface{} `field:"optional" json:"trustedLaunchSupported" yaml:"trustedLaunchSupported"`
}

