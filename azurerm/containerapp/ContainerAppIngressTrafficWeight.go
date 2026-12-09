// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerapp


type ContainerAppIngressTrafficWeight struct {
	// The percentage of traffic which should be sent this revision.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#percentage ContainerApp#percentage}
	Percentage *float64 `field:"required" json:"percentage" yaml:"percentage"`
	// The label to apply to the revision as a name prefix for routing traffic.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#label ContainerApp#label}
	Label *string `field:"optional" json:"label" yaml:"label"`
	// This traffic Weight applies to the latest stable Container Revision.
	//
	// At most only one `traffic_weight` block can have the `latest_revision` set to `true`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#latest_revision ContainerApp#latest_revision}
	LatestRevision interface{} `field:"optional" json:"latestRevision" yaml:"latestRevision"`
	// The suffix string to which this `traffic_weight` applies.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app#revision_suffix ContainerApp#revision_suffix}
	RevisionSuffix *string `field:"optional" json:"revisionSuffix" yaml:"revisionSuffix"`
}

