// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package eventhub


type EventhubCaptureDescriptionDestination struct {
	// The Blob naming convention for archiving.
	//
	// e.g. `{Namespace}/{EventHub}/{PartitionId}/{Year}/{Month}/{Day}/{Hour}/{Minute}/{Second}`. Here all the parameters (Namespace, EventHub, etc.) are mandatory irrespective of order.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#archive_name_format Eventhub#archive_name_format}
	ArchiveNameFormat *string `field:"required" json:"archiveNameFormat" yaml:"archiveNameFormat"`
	// The name of the Container within the Blob Storage Account where messages should be archived.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#blob_container_name Eventhub#blob_container_name}
	BlobContainerName *string `field:"required" json:"blobContainerName" yaml:"blobContainerName"`
	// The Name of the Destination where the capture should take place.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#name Eventhub#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the Blob Storage Account where messages should be archived.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#storage_account_id Eventhub#storage_account_id}
	StorageAccountId *string `field:"required" json:"storageAccountId" yaml:"storageAccountId"`
	// The ID of the User Assigned Identity that is used to authenticate the Blob Storage Account where messages should be archived.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#storage_authentication_id Eventhub#storage_authentication_id}
	StorageAuthenticationId *string `field:"optional" json:"storageAuthenticationId" yaml:"storageAuthenticationId"`
	// The identity used to authenticate the Blob Storage Account where messages should be archived.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/hashicorp/azurerm/5.16.0/docs/resources/eventhub#storage_authentication_type Eventhub#storage_authentication_type}
	StorageAuthenticationType *string `field:"optional" json:"storageAuthenticationType" yaml:"storageAuthenticationType"`
}

