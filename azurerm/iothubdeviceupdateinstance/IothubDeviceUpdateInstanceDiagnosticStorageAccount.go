// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package iothubdeviceupdateinstance


type IothubDeviceUpdateInstanceDiagnosticStorageAccount struct {
	// Resource ID of the Diagnostic Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_device_update_instance#id IothubDeviceUpdateInstance#id}
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"required" json:"id" yaml:"id"`
	// Connection String of the Diagnostic Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_device_update_instance#connection_string IothubDeviceUpdateInstance#connection_string}
	ConnectionString *string `field:"optional" json:"connectionString" yaml:"connectionString"`
	// Connection String of the Diagnostic Storage Account.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_device_update_instance#connection_string_wo IothubDeviceUpdateInstance#connection_string_wo}
	ConnectionStringWo *string `field:"optional" json:"connectionStringWo" yaml:"connectionStringWo"`
	// An integer value used to trigger an update for `connection_string_wo`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/iothub_device_update_instance#connection_string_wo_version IothubDeviceUpdateInstance#connection_string_wo_version}
	ConnectionStringWoVersion *float64 `field:"optional" json:"connectionStringWoVersion" yaml:"connectionStringWoVersion"`
}

