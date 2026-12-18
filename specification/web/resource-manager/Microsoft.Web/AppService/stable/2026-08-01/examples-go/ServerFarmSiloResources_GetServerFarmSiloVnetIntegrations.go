package armappservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v6"
)

// Generated from example definition: 2026-08-01/ServerFarmSiloResources_GetServerFarmSiloVnetIntegrations.json
func ExampleServerFarmSiloResourcesClient_GetServerFarmSiloVNETIntegrations_getTheVirtualNetworkIntegrationsOfAnAppServicePlanSilo() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armappservice.NewClientFactory("34adfa4f-cedf-4dc0-ba29-b6d1a69ab345", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewServerFarmSiloResourcesClient().GetServerFarmSiloVNETIntegrations(ctx, "testrg123", "testsf6141", "silo1", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armappservice.ServerFarmSiloResourcesClientGetServerFarmSiloVNETIntegrationsResponse{
	// 	ServerFarmSiloVNETIntegrationsResult: armappservice.ServerFarmSiloVNETIntegrationsResult{
	// 		ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/serverfarms/testsf6141-silo1/virtualNetworkIntegrations"),
	// 		Type: to.Ptr("Microsoft.Web/serverfarms/virtualNetworkIntegrations"),
	// 		Location: to.Ptr("West US 2"),
	// 		Properties: []*armappservice.ServerFarmSiloVNETIntegration{
	// 			{
	// 				SubnetResourceID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Network/virtualNetworks/vnet1/subnets/silo-subnet"),
	// 				SubnetIPAllocation: &armappservice.ServerFarmSiloSubnetIPAllocation{
	// 					SubnetIPAddressesAvailable: to.Ptr[int32](59),
	// 					SubnetIPAddressesUsed: to.Ptr[int32](0),
	// 				},
	// 				ResourceAllocation: &armappservice.ServerFarmSiloResourceAllocation{
	// 					ConnectedServerFarmsID: []*string{
	// 						to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/serverfarms/testsf6141-silo1"),
	// 					},
	// 					ConnectedSitesID: []*string{
	// 						to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/sites/sitef6141-silo1"),
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
