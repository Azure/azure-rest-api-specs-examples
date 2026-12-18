package armappservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v6"
)

// Generated from example definition: 2026-08-01/ManagedTrafficConfigResources_ListManagedTrafficConfigs.json
func ExampleManagedTrafficConfigResourcesClient_NewListManagedTrafficConfigsPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armappservice.NewClientFactory("34adfa4f-cedf-4dc0-ba29-b6d1a69ab345", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewManagedTrafficConfigResourcesClient().NewListManagedTrafficConfigsPager("testrg123", "sitef6141", nil)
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
		// page = armappservice.ManagedTrafficConfigResourcesClientListManagedTrafficConfigsResponse{
		// 	ManagedTrafficConfigCollection: armappservice.ManagedTrafficConfigCollection{
		// 		Value: []*armappservice.ManagedTrafficConfigResource{
		// 			{
		// 				ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/sites/sitef6141/managedTrafficConfig/default"),
		// 				Name: to.Ptr("default"),
		// 				Type: to.Ptr("Microsoft.Web/sites/managedTrafficConfig"),
		// 				Properties: &armappservice.ManagedTrafficConfigProperties{
		// 					TrafficMode: to.Ptr(armappservice.SiloFailOverModeActive),
		// 					Endpoints: []*armappservice.EndpointTrafficConfig{
		// 						{
		// 							Region: to.Ptr("eastus"),
		// 							Weight: to.Ptr[int32](700),
		// 							IsWeightAutoComputed: to.Ptr(true),
		// 						},
		// 						{
		// 							Region: to.Ptr("westus2"),
		// 							Weight: to.Ptr[int32](300),
		// 							IsWeightAutoComputed: to.Ptr(true),
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
