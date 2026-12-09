// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datafactorylinkedserviceazuredatabricks


type DataFactoryLinkedServiceAzureDatabricksInstancePool struct {
	// Spark version of the cluster.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_linked_service_azure_databricks#cluster_version DataFactoryLinkedServiceAzureDatabricks#cluster_version}
	ClusterVersion *string `field:"required" json:"clusterVersion" yaml:"clusterVersion"`
	// Identifier of the instance pool within the linked ADB instance.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_linked_service_azure_databricks#instance_pool_id DataFactoryLinkedServiceAzureDatabricks#instance_pool_id}
	InstancePoolId *string `field:"required" json:"instancePoolId" yaml:"instancePoolId"`
	// The max number of worker nodes.
	//
	// Set this value if you want to enable autoscaling between the `min_number_of_workers` and this value. Omit this value to use a fixed number of workers defined in the `min_number_of_workers` property.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_linked_service_azure_databricks#max_number_of_workers DataFactoryLinkedServiceAzureDatabricks#max_number_of_workers}
	MaxNumberOfWorkers *float64 `field:"optional" json:"maxNumberOfWorkers" yaml:"maxNumberOfWorkers"`
	// The minimum number of worker nodes.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/data_factory_linked_service_azure_databricks#min_number_of_workers DataFactoryLinkedServiceAzureDatabricks#min_number_of_workers}
	MinNumberOfWorkers *float64 `field:"optional" json:"minNumberOfWorkers" yaml:"minNumberOfWorkers"`
}

