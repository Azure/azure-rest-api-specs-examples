package armappservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v6"
)

// Generated from example definition: 2026-08-01/ServerFarmSiloResources_CreateOrUpdateServerFarmSilo.json
func ExampleServerFarmSiloResourcesClient_BeginCreateOrUpdateServerFarmSilo() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armappservice.NewClientFactory("34adfa4f-cedf-4dc0-ba29-b6d1a69ab345", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewServerFarmSiloResourcesClient().BeginCreateOrUpdateServerFarmSilo(ctx, "testrg123", "testsf6141", "silo1", armappservice.ServerFarmSilo{
		Location: to.Ptr("West US 2"),
		Properties: &armappservice.ServerFarmSiloProperties{
			PrimaryServerFarmName:  to.Ptr("testsf6141"),
			PrimaryLocation:        to.Ptr("East US"),
			SiloLocation:           to.Ptr("West US 2"),
			InstanceNumberOverride: to.Ptr[int32](3),
			ZoneRedundantOverride:  to.Ptr(true),
		},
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
	// res = armappservice.ServerFarmSiloResourcesClientCreateOrUpdateServerFarmSiloResponse{
	// 	ServerFarmSilo: armappservice.ServerFarmSilo{
	// 		ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/serverfarms/testsf6141/silos/silo1"),
	// 		Name: to.Ptr("silo1"),
	// 		Type: to.Ptr("Microsoft.Web/serverfarms/silos"),
	// 		Location: to.Ptr("West US 2"),
	// 		Properties: &armappservice.ServerFarmSiloProperties{
	// 			SiloLocation: to.Ptr("West US 2"),
	// 			PrimaryServerFarmName: to.Ptr("testsf6141"),
	// 			PrimaryLocation: to.Ptr("East US"),
	// 			InstanceNumberOverride: to.Ptr[int32](3),
	// 			ZoneRedundantOverride: to.Ptr(true),
	// 			ProvisioningState: to.Ptr(armappservice.SiloProvisioningStateSucceeded),
	// 			CreatedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 0, 0, 0, time.UTC)),
	// 			LastModifiedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 30, 0, 0, time.UTC)),
	// 		},
	// 	},
	// }
}
