// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iotsecuritydevicegroup


type IotSecurityDeviceGroupRangeRule struct {
	// The time range. Represented in ISO 8601 duration format.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#duration IotSecurityDeviceGroup#duration}
	Duration *string `field:"required" json:"duration" yaml:"duration"`
	// The maximum threshold in the given time window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#max IotSecurityDeviceGroup#max}
	Max *float64 `field:"required" json:"max" yaml:"max"`
	// The minimum threshold in the given time window.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#min IotSecurityDeviceGroup#min}
	Min *float64 `field:"required" json:"min" yaml:"min"`
	// The type of supported rule type.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#type IotSecurityDeviceGroup#type}
	Type *string `field:"required" json:"type" yaml:"type"`
}

