// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package managedredis


type ManagedRedisDefaultDatabaseModule struct {
	// The name which should be used for this module.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#name ManagedRedis#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// Configuration options for the module (e.g. `ERROR_RATE 0.00 INITIAL_SIZE 400`).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/managed_redis#args ManagedRedis#args}
	Args *string `field:"optional" json:"args" yaml:"args"`
}

