package armappservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v6"
)

// Generated from example definition: 2026-08-01/SiteSiloResources_CreateOrUpdateSiteSilo.json
func ExampleSiteSiloResourcesClient_BeginCreateOrUpdateSiteSilo() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armappservice.NewClientFactory("34adfa4f-cedf-4dc0-ba29-b6d1a69ab345", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSiteSiloResourcesClient().BeginCreateOrUpdateSiteSilo(ctx, "testrg123", "sitef6141", "silo1", armappservice.SiteSilo{
		Location: to.Ptr("West US 2"),
		Properties: &armappservice.SiteSiloProperties{
			PrimarySiteName: to.Ptr("sitef6141"),
			PrimaryLocation: to.Ptr("East US"),
			SiloLocation:    to.Ptr("West US 2"),
			EndpointStatus:  to.Ptr("Enabled"),
			TrafficMode:     to.Ptr(armappservice.SiloFailOverModeActive),
			NetworkingOverride: &armappservice.SiloNetworkingOverride{
				VnetIntegrationOverride: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Network/virtualNetworks/vnet1/subnets/silo-subnet"),
			},
			FollowLastKnownGood: to.Ptr(false),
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
	// res = armappservice.SiteSiloResourcesClientCreateOrUpdateSiteSiloResponse{
	// 	SiteSilo: armappservice.SiteSilo{
	// 		ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/sites/sitef6141/silos/silo1"),
	// 		Name: to.Ptr("silo1"),
	// 		Type: to.Ptr("Microsoft.Web/sites/silos"),
	// 		Location: to.Ptr("West US 2"),
	// 		Properties: &armappservice.SiteSiloProperties{
	// 			SiloLocation: to.Ptr("West US 2"),
	// 			PrimarySiteName: to.Ptr("sitef6141"),
	// 			PrimaryLocation: to.Ptr("East US"),
	// 			EndpointStatus: to.Ptr("Enabled"),
	// 			TrafficMode: to.Ptr(armappservice.SiloFailOverModeActive),
	// 			NetworkingOverride: &armappservice.SiloNetworkingOverride{
	// 				VnetIntegrationOverride: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Network/virtualNetworks/vnet1/subnets/silo-subnet"),
	// 			},
	// 			ProvisioningState: to.Ptr(armappservice.SiloProvisioningStateSucceeded),
	// 			FollowLastKnownGood: to.Ptr(false),
	// 			DefaultHostName: to.Ptr("sitef6141-silo1.azurewebsites.net"),
	// 			GlobalHostName: to.Ptr("sitef6141.azurewebsites.net"),
	// 			MonitorStatus: to.Ptr("Online"),
	// 			CreatedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 0, 0, 0, time.UTC)),
	// 			LastModifiedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 30, 0, 0, time.UTC)),
	// 		},
	// 	},
	// }
}
