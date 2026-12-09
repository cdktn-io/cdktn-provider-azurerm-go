// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolume


type NetappVolumeCoolAccess struct {
	// The coolness period in days for the volume. Possible vales are between `2` and `183`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#coolness_period_in_days NetappVolume#coolness_period_in_days}
	CoolnessPeriodInDays *float64 `field:"required" json:"coolnessPeriodInDays" yaml:"coolnessPeriodInDays"`
	// The cool access retrieval policy for the volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#retrieval_policy NetappVolume#retrieval_policy}
	RetrievalPolicy *string `field:"required" json:"retrievalPolicy" yaml:"retrievalPolicy"`
	// The cool access tiering policy for the volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#tiering_policy NetappVolume#tiering_policy}
	TieringPolicy *string `field:"required" json:"tieringPolicy" yaml:"tieringPolicy"`
}

