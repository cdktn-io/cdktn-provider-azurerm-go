// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package mssqljobstep

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type MssqlJobStepConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// The ID of the Elastic Job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#job_id MssqlJobStep#job_id}
	JobId *string `field:"required" json:"jobId" yaml:"jobId"`
	// The index at which to insert this Elastic Job Step into the Elastic Job.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#job_step_index MssqlJobStep#job_step_index}
	JobStepIndex *float64 `field:"required" json:"jobStepIndex" yaml:"jobStepIndex"`
	// The ID of the Elastic Job Target Group.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#job_target_group_id MssqlJobStep#job_target_group_id}
	JobTargetGroupId *string `field:"required" json:"jobTargetGroupId" yaml:"jobTargetGroupId"`
	// The name which should be used for this Elastic Job Step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#name MssqlJobStep#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The T-SQL script to be executed by this Elastic Job Step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#sql_script MssqlJobStep#sql_script}
	SqlScript *string `field:"required" json:"sqlScript" yaml:"sqlScript"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#id MssqlJobStep#id}.
	//
	// Please be aware that the id field is automatically added to all resources in Terraform providers using a Terraform provider SDK version below 2.
	// If you experience problems setting this value it might not be settable. Please take a look at the provider documentation to ensure it should be settable.
	Id *string `field:"optional" json:"id" yaml:"id"`
	// The initial retry interval in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#initial_retry_interval_seconds MssqlJobStep#initial_retry_interval_seconds}
	InitialRetryIntervalSeconds *float64 `field:"optional" json:"initialRetryIntervalSeconds" yaml:"initialRetryIntervalSeconds"`
	// The ID of the Elastic Job Credential to use when executing this Elastic Job Step.
	//
	// Omit this argument to run the step under the Job Agent's Managed Identity (user-assigned).
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#job_credential_id MssqlJobStep#job_credential_id}
	JobCredentialId *string `field:"optional" json:"jobCredentialId" yaml:"jobCredentialId"`
	// The maximum retry interval in seconds.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#maximum_retry_interval_seconds MssqlJobStep#maximum_retry_interval_seconds}
	MaximumRetryIntervalSeconds *float64 `field:"optional" json:"maximumRetryIntervalSeconds" yaml:"maximumRetryIntervalSeconds"`
	// output_target block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#output_target MssqlJobStep#output_target}
	OutputTarget *MssqlJobStepOutputTarget `field:"optional" json:"outputTarget" yaml:"outputTarget"`
	// The number of retry attempts.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#retry_attempts MssqlJobStep#retry_attempts}
	RetryAttempts *float64 `field:"optional" json:"retryAttempts" yaml:"retryAttempts"`
	// The multiplier for time between retries.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#retry_interval_backoff_multiplier MssqlJobStep#retry_interval_backoff_multiplier}
	RetryIntervalBackoffMultiplier *float64 `field:"optional" json:"retryIntervalBackoffMultiplier" yaml:"retryIntervalBackoffMultiplier"`
	// timeouts block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#timeouts MssqlJobStep#timeouts}
	Timeouts *MssqlJobStepTimeouts `field:"optional" json:"timeouts" yaml:"timeouts"`
	// The execution timeout in seconds for this Elastic Job Step.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/mssql_job_step#timeout_seconds MssqlJobStep#timeout_seconds}
	TimeoutSeconds *float64 `field:"optional" json:"timeoutSeconds" yaml:"timeoutSeconds"`
}

