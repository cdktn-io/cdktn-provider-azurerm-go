// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vmwarecluster

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type VmwareClusterConfig struct {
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
	// The count of the Azure VMware Solution Cluster nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_cluster#cluster_node_count VmwareCluster#cluster_node_count}
	ClusterNodeCount *float64 `field:"required" json:"clusterNodeCount" yaml:"clusterNodeCount"`
	// The name which should be used for this Azure VMware Solution Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_cluster#name VmwareCluster#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The Cluster SKU to use.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_cluster#sku_name VmwareCluster#sku_name}
	SkuName *string `field:"required" json:"skuName" yaml:"skuName"`
	// The ID of the Azure VMware Solution Private Cloud in which to create this Cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_cluster#vmware_cloud_id VmwareCluster#vmware_cloud_id}
	VmwareCloudId *string `field:"required" json:"vmwareCloudId" yaml:"vmwareCloudId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_cluster#id VmwareCluster#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vmware_cluster#timeouts VmwareCluster#timeouts}
	Timeouts *VmwareClusterTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
}

