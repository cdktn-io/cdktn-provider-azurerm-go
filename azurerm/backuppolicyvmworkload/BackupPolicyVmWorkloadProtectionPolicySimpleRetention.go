// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package backuppolicyvmworkload


type BackupPolicyVmWorkloadProtectionPolicySimpleRetention struct {
	// The count that is used to count retention duration with duration type `Days`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/backup_policy_vm_workload#count BackupPolicyVmWorkload#count}
	Count *float64 `field:"required" json:"count" yaml:"count"`
}

