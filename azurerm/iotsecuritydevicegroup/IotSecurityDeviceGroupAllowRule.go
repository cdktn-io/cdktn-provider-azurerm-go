// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iotsecuritydevicegroup


type IotSecurityDeviceGroupAllowRule struct {
	// Which IP is not allowed to be connected to in current device group for inbound connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#connection_from_ips_not_allowed IotSecurityDeviceGroup#connection_from_ips_not_allowed}
	ConnectionFromIpsNotAllowed *[]*string `field:"optional" json:"connectionFromIpsNotAllowed" yaml:"connectionFromIpsNotAllowed"`
	// Which IP is not allowed to be connected to in current device group for outbound connection.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#connection_to_ips_not_allowed IotSecurityDeviceGroup#connection_to_ips_not_allowed}
	ConnectionToIpsNotAllowed *[]*string `field:"optional" json:"connectionToIpsNotAllowed" yaml:"connectionToIpsNotAllowed"`
	// Which local user is not allowed to login in current device group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#local_users_not_allowed IotSecurityDeviceGroup#local_users_not_allowed}
	LocalUsersNotAllowed *[]*string `field:"optional" json:"localUsersNotAllowed" yaml:"localUsersNotAllowed"`
	// Which process is not allowed to be executed in current device group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iot_security_device_group#processes_not_allowed IotSecurityDeviceGroup#processes_not_allowed}
	ProcessesNotAllowed *[]*string `field:"optional" json:"processesNotAllowed" yaml:"processesNotAllowed"`
}

