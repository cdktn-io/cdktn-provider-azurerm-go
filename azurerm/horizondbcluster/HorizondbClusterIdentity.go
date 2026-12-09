// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package horizondbcluster


type HorizondbClusterIdentity struct {
	// A set of User Assigned Managed Identity IDs to assign to this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_cluster#identity_ids HorizondbCluster#identity_ids}
	IdentityIds *[]*string `field:"required" json:"identityIds" yaml:"identityIds"`
	// The type of Managed Service Identity to configure on this resource.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/horizondb_cluster#type HorizondbCluster#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

