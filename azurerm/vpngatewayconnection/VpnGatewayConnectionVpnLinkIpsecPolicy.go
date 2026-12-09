// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package vpngatewayconnection


type VpnGatewayConnectionVpnLinkIpsecPolicy struct {
	// The DH Group used in IKE Phase 1 for initial SA.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#dh_group VpnGatewayConnection#dh_group}
	DhGroup *string `field:"required" json:"dhGroup" yaml:"dhGroup"`
	// The IPSec encryption algorithm (IKE phase 1).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#encryption_algorithm VpnGatewayConnection#encryption_algorithm}
	EncryptionAlgorithm *string `field:"required" json:"encryptionAlgorithm" yaml:"encryptionAlgorithm"`
	// The IKE encryption algorithm (IKE phase 2).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#ike_encryption_algorithm VpnGatewayConnection#ike_encryption_algorithm}
	IkeEncryptionAlgorithm *string `field:"required" json:"ikeEncryptionAlgorithm" yaml:"ikeEncryptionAlgorithm"`
	// The IKE integrity algorithm (IKE phase 2).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#ike_integrity_algorithm VpnGatewayConnection#ike_integrity_algorithm}
	IkeIntegrityAlgorithm *string `field:"required" json:"ikeIntegrityAlgorithm" yaml:"ikeIntegrityAlgorithm"`
	// The IPSec integrity algorithm (IKE phase 1).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#integrity_algorithm VpnGatewayConnection#integrity_algorithm}
	IntegrityAlgorithm *string `field:"required" json:"integrityAlgorithm" yaml:"integrityAlgorithm"`
	// The Pfs Group used in IKE Phase 2 for the new child SA.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#pfs_group VpnGatewayConnection#pfs_group}
	PfsGroup *string `field:"required" json:"pfsGroup" yaml:"pfsGroup"`
	// The IPSec Security Association (also called Quick Mode or Phase 2 SA) payload size in KB for the site to site VPN tunnel.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#sa_data_size_kb VpnGatewayConnection#sa_data_size_kb}
	SaDataSizeKb *float64 `field:"required" json:"saDataSizeKb" yaml:"saDataSizeKb"`
	// The IPSec Security Association (also called Quick Mode or Phase 2 SA) lifetime in seconds for the site to site VPN tunnel.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/vpn_gateway_connection#sa_lifetime_sec VpnGatewayConnection#sa_lifetime_sec}
	SaLifetimeSec *float64 `field:"required" json:"saLifetimeSec" yaml:"saLifetimeSec"`
}

