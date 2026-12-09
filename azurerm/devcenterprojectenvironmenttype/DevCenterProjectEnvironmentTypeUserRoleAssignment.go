// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package devcenterprojectenvironmenttype


type DevCenterProjectEnvironmentTypeUserRoleAssignment struct {
	// A list of roles to assign to the `user_id`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_environment_type#roles DevCenterProjectEnvironmentType#roles}
	Roles *[]*string `field:"required" json:"roles" yaml:"roles"`
	// The user object ID that is assigned roles.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/dev_center_project_environment_type#user_id DevCenterProjectEnvironmentType#user_id}
	UserId *string `field:"required" json:"userId" yaml:"userId"`
}

