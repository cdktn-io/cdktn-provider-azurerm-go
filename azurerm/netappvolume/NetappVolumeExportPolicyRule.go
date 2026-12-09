// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package netappvolume


type NetappVolumeExportPolicyRule struct {
	// A list of allowed clients IPv4 addresses.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#allowed_clients NetappVolume#allowed_clients}
	AllowedClients *[]*string `field:"required" json:"allowedClients" yaml:"allowedClients"`
	// The index number of the rule.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#rule_index NetappVolume#rule_index}
	RuleIndex *float64 `field:"required" json:"ruleIndex" yaml:"ruleIndex"`
	// Whether Kerberos 5i read-only is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_5i_read_only_enabled NetappVolume#kerberos_5i_read_only_enabled}
	Kerberos5IReadOnlyEnabled interface{} `field:"optional" json:"kerberos5IReadOnlyEnabled" yaml:"kerberos5IReadOnlyEnabled"`
	// Whether Kerberos 5i read/write is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_5i_read_write_enabled NetappVolume#kerberos_5i_read_write_enabled}
	Kerberos5IReadWriteEnabled interface{} `field:"optional" json:"kerberos5IReadWriteEnabled" yaml:"kerberos5IReadWriteEnabled"`
	// Whether Kerberos 5p read-only is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_5p_read_only_enabled NetappVolume#kerberos_5p_read_only_enabled}
	Kerberos5PReadOnlyEnabled interface{} `field:"optional" json:"kerberos5PReadOnlyEnabled" yaml:"kerberos5PReadOnlyEnabled"`
	// Whether Kerberos 5p read/write is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_5p_read_write_enabled NetappVolume#kerberos_5p_read_write_enabled}
	Kerberos5PReadWriteEnabled interface{} `field:"optional" json:"kerberos5PReadWriteEnabled" yaml:"kerberos5PReadWriteEnabled"`
	// Whether Kerberos 5 read-only access is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_5_read_only_enabled NetappVolume#kerberos_5_read_only_enabled}
	Kerberos5ReadOnlyEnabled interface{} `field:"optional" json:"kerberos5ReadOnlyEnabled" yaml:"kerberos5ReadOnlyEnabled"`
	// Whether Kerberos 5 read/write is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#kerberos_5_read_write_enabled NetappVolume#kerberos_5_read_write_enabled}
	Kerberos5ReadWriteEnabled interface{} `field:"optional" json:"kerberos5ReadWriteEnabled" yaml:"kerberos5ReadWriteEnabled"`
	// A list of allowed protocols. Only a single element is supported at this time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#protocol NetappVolume#protocol}
	Protocol *[]*string `field:"optional" json:"protocol" yaml:"protocol"`
	// Whether root access is permitted to this volume.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#root_access_enabled NetappVolume#root_access_enabled}
	RootAccessEnabled interface{} `field:"optional" json:"rootAccessEnabled" yaml:"rootAccessEnabled"`
	// Whether the unix filesystem is read-only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#unix_read_only NetappVolume#unix_read_only}
	UnixReadOnly interface{} `field:"optional" json:"unixReadOnly" yaml:"unixReadOnly"`
	// Whether the unix filesystem is read-write.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/netapp_volume#unix_read_write NetappVolume#unix_read_write}
	UnixReadWrite interface{} `field:"optional" json:"unixReadWrite" yaml:"unixReadWrite"`
}

