// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package servicefabriccluster


type ServiceFabricClusterUpgradePolicy struct {
	// delta_health_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#delta_health_policy ServiceFabricCluster#delta_health_policy}
	DeltaHealthPolicy *ServiceFabricClusterUpgradePolicyDeltaHealthPolicy `field:"optional" json:"deltaHealthPolicy" yaml:"deltaHealthPolicy"`
	// Whether to restart the Service Fabric node even if only dynamic configurations have changed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#force_restart_enabled ServiceFabricCluster#force_restart_enabled}
	ForceRestartEnabled interface{} `field:"optional" json:"forceRestartEnabled" yaml:"forceRestartEnabled"`
	// The duration, in `hh:mm:ss` string format, after which Service Fabric retries the health check if the previous health check fails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#health_check_retry_timeout ServiceFabricCluster#health_check_retry_timeout}
	HealthCheckRetryTimeout *string `field:"optional" json:"healthCheckRetryTimeout" yaml:"healthCheckRetryTimeout"`
	// The duration, in `hh:mm:ss` string format, that Service Fabric waits to verify that the cluster is stable before it continues to the next upgrade domain or completes the upgrade.
	//
	// This wait duration prevents undetected changes of health right after the health check is performed.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#health_check_stable_duration ServiceFabricCluster#health_check_stable_duration}
	HealthCheckStableDuration *string `field:"optional" json:"healthCheckStableDuration" yaml:"healthCheckStableDuration"`
	// The duration, in `hh:mm:ss` string format, that Service Fabric waits before it performs the initial health check after it finishes the upgrade on the upgrade domain.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#health_check_wait_duration ServiceFabricCluster#health_check_wait_duration}
	HealthCheckWaitDuration *string `field:"optional" json:"healthCheckWaitDuration" yaml:"healthCheckWaitDuration"`
	// health_policy block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#health_policy ServiceFabricCluster#health_policy}
	HealthPolicy *ServiceFabricClusterUpgradePolicyHealthPolicy `field:"optional" json:"healthPolicy" yaml:"healthPolicy"`
	// The duration, in `hh:mm:ss` string format, that Service Fabric takes to upgrade a single upgrade domain.
	//
	// After this period, the upgrade fails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#upgrade_domain_timeout ServiceFabricCluster#upgrade_domain_timeout}
	UpgradeDomainTimeout *string `field:"optional" json:"upgradeDomainTimeout" yaml:"upgradeDomainTimeout"`
	// The duration, in `hh:mm:ss` string format, that Service Fabric waits for a replica set to reconfigure into a safe state, if it is not already in a safe state, before Service Fabric proceeds with the upgrade.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#upgrade_replica_set_check_timeout ServiceFabricCluster#upgrade_replica_set_check_timeout}
	UpgradeReplicaSetCheckTimeout *string `field:"optional" json:"upgradeReplicaSetCheckTimeout" yaml:"upgradeReplicaSetCheckTimeout"`
	// The duration, in `hh:mm:ss` string format, that Service Fabric takes for the entire upgrade.
	//
	// After this period, the upgrade fails.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/service_fabric_cluster#upgrade_timeout ServiceFabricCluster#upgrade_timeout}
	UpgradeTimeout *string `field:"optional" json:"upgradeTimeout" yaml:"upgradeTimeout"`
}

