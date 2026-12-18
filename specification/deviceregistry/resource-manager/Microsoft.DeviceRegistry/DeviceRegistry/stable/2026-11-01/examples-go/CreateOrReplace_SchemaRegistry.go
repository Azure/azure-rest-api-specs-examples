package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/CreateOrReplace_SchemaRegistry.json
func ExampleSchemaRegistriesClient_BeginCreateOrReplace() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSchemaRegistriesClient().BeginCreateOrReplace(ctx, "myResourceGroup", "my-schema-registry", armdeviceregistry.SchemaRegistry{
		Properties: &armdeviceregistry.SchemaRegistryProperties{
			Namespace:                  to.Ptr("sr-namespace-001"),
			DisplayName:                to.Ptr("Schema Registry namespace 001"),
			Description:                to.Ptr("This is a sample Schema Registry"),
			StorageAccountContainerURL: to.Ptr("https://my-blob-storage.blob.core.windows.net/my-container"),
		},
		Tags:     map[string]*string{},
		Location: to.Ptr("West Europe"),
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	res, err := poller.PollUntilDone(ctx, nil)
	if err != nil {
		log.Fatalf("failed to poll the result: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armdeviceregistry.SchemaRegistriesClientCreateOrReplaceResponse{
	// 	SchemaRegistry: armdeviceregistry.SchemaRegistry{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.DeviceRegistry/schemaRegistries/my-schema-registry"),
	// 		Name: to.Ptr("my-schema-registry"),
	// 		Type: to.Ptr("Microsoft.DeviceRegistry/schemaRegistries"),
	// 		Location: to.Ptr("West Europe"),
	// 		Tags: map[string]*string{
	// 		},
	// 		SystemData: &armdeviceregistry.SystemData{
	// 			CreatedBy: to.Ptr("2ta23112-4596-44ff-b773-19405922bfc1"),
	// 			CreatedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			CreatedAt: to.Ptr(time.Date(2022, time.November, 16, 0, 36, 43, 251689900, time.UTC)),
	// 			LastModifiedBy: to.Ptr("2ta23112-4596-44ff-b773-19405922bfc1"),
	// 			LastModifiedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2022, time.November, 16, 1, 37, 16, 92279300, time.UTC)),
	// 		},
	// 		Properties: &armdeviceregistry.SchemaRegistryProperties{
	// 			UUID: to.Ptr("0796f7c1-f2c8-44d7-9f5b-9a6f9522a85d"),
	// 			Namespace: to.Ptr("sr-namespace-001"),
	// 			DisplayName: to.Ptr("Schema Registry namespace 001"),
	// 			Description: to.Ptr("This is a sample Schema Registry"),
	// 			StorageAccountContainerURL: to.Ptr("https://my-blob-storage.blob.core.windows.net/my-container"),
	// 			ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
