package armappservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v6"
)

// Generated from example definition: 2026-08-01/SiteSiloResources_ListSiteSilos.json
func ExampleSiteSiloResourcesClient_NewListSiteSilosPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armappservice.NewClientFactory("34adfa4f-cedf-4dc0-ba29-b6d1a69ab345", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewSiteSiloResourcesClient().NewListSiteSilosPager("testrg123", "sitef6141", nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatalf("failed to advance page: %v", err)
		}
		for _, v := range page.Value {
			// You could use page here. We use blank identifier for just demo purposes.
			_ = v
		}
		// If the HTTP response code is 200 as defined in example definition, your page structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
		// page = armappservice.SiteSiloResourcesClientListSiteSilosResponse{
		// 	SiteSiloCollection: armappservice.SiteSiloCollection{
		// 		Value: []*armappservice.SiteSilo{
		// 			{
		// 				ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/sites/sitef6141/silos/silo1"),
		// 				Name: to.Ptr("silo1"),
		// 				Type: to.Ptr("Microsoft.Web/sites/silos"),
		// 				Location: to.Ptr("West US 2"),
		// 				Properties: &armappservice.SiteSiloProperties{
		// 					SiloLocation: to.Ptr("West US 2"),
		// 					PrimarySiteName: to.Ptr("sitef6141"),
		// 					PrimaryLocation: to.Ptr("East US"),
		// 					EndpointStatus: to.Ptr("Enabled"),
		// 					TrafficMode: to.Ptr(armappservice.SiloFailOverModeActive),
		// 					NetworkingOverride: &armappservice.SiloNetworkingOverride{
		// 						VnetIntegrationOverride: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Network/virtualNetworks/vnet1/subnets/silo-subnet"),
		// 					},
		// 					ProvisioningState: to.Ptr(armappservice.SiloProvisioningStateSucceeded),
		// 					FollowLastKnownGood: to.Ptr(false),
		// 					RevisionNumber: to.Ptr[int64](1),
		// 					DefaultHostName: to.Ptr("sitef6141-silo1.azurewebsites.net"),
		// 					GlobalHostName: to.Ptr("sitef6141.azurewebsites.net"),
		// 					MonitorStatus: to.Ptr("Online"),
		// 					CreatedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 0, 0, 0, time.UTC)),
		// 					LastModifiedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 30, 0, 0, time.UTC)),
		// 					InboundIPAddress: to.Ptr("20.51.12.34"),
		// 					PossibleInboundIPAddresses: to.Ptr("20.51.12.34"),
		// 					OutboundIPAddresses: to.Ptr("20.51.12.40,20.51.12.41"),
		// 					PossibleOutboundIPAddresses: to.Ptr("20.51.12.40,20.51.12.41,20.51.12.42,20.51.12.43"),
		// 				},
		// 			},
		// 			{
		// 				ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/sites/sitef6141/silos/silo2"),
		// 				Name: to.Ptr("silo2"),
		// 				Type: to.Ptr("Microsoft.Web/sites/silos"),
		// 				Location: to.Ptr("Central US"),
		// 				Properties: &armappservice.SiteSiloProperties{
		// 					SiloLocation: to.Ptr("Central US"),
		// 					PrimarySiteName: to.Ptr("sitef6141"),
		// 					PrimaryLocation: to.Ptr("East US"),
		// 					EndpointStatus: to.Ptr("Enabled"),
		// 					ProvisioningState: to.Ptr(armappservice.SiloProvisioningStateDegraded),
		// 					ProvisioningDetails: to.Ptr("The most recent configuration sync to this silo did not complete. The silo is still serving its previous revision."),
		// 					ErrorCode: to.Ptr("SiloRevisionSyncFailed"),
		// 					FollowLastKnownGood: to.Ptr(false),
		// 					RevisionNumber: to.Ptr[int64](6),
		// 					DefaultHostName: to.Ptr("sitef6141-silo2.azurewebsites.net"),
		// 					GlobalHostName: to.Ptr("sitef6141.azurewebsites.net"),
		// 					MonitorStatus: to.Ptr("Online"),
		// 					CreatedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 0, 0, 0, time.UTC)),
		// 					LastModifiedTime: to.Ptr(time.Date(2026, time.August, 1, 12, 45, 0, 0, time.UTC)),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
