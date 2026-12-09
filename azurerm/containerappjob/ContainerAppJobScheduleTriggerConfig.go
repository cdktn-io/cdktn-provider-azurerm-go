// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package containerappjob


type ContainerAppJobScheduleTriggerConfig struct {
	// Cron formatted repeating schedule of a Cron Job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#cron_expression ContainerAppJob#cron_expression}
	CronExpression *string `field:"required" json:"cronExpression" yaml:"cronExpression"`
	// Number of parallel replicas of a job that can run at a given time.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#parallelism ContainerAppJob#parallelism}
	Parallelism *float64 `field:"optional" json:"parallelism" yaml:"parallelism"`
	// Minimum number of successful replica completions before overall job completion.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/container_app_job#replica_completion_count ContainerAppJob#replica_completion_count}
	ReplicaCompletionCount *float64 `field:"optional" json:"replicaCompletionCount" yaml:"replicaCompletionCount"`
}

