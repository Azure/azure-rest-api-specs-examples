package armappservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/appservice/armappservice/v6"
)

// Generated from example definition: 2026-08-01/ManagedTrafficConfigResources_UpdateManagedTrafficConfig.json
func ExampleManagedTrafficConfigResourcesClient_UpdateManagedTrafficConfig() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armappservice.NewClientFactory("34adfa4f-cedf-4dc0-ba29-b6d1a69ab345", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewManagedTrafficConfigResourcesClient().UpdateManagedTrafficConfig(ctx, "testrg123", "sitef6141", armappservice.ManagedTrafficConfigResource{
		Properties: &armappservice.ManagedTrafficConfigProperties{
			TrafficMode: to.Ptr(armappservice.SiloFailOverModePassive),
			Endpoints: []*armappservice.EndpointTrafficConfig{
				{
					Region:   to.Ptr("eastus"),
					Priority: to.Ptr[int32](1),
				},
				{
					Region:   to.Ptr("westus2"),
					Priority: to.Ptr[int32](2),
				},
			},
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armappservice.ManagedTrafficConfigResourcesClientUpdateManagedTrafficConfigResponse{
	// 	ManagedTrafficConfigResource: armappservice.ManagedTrafficConfigResource{
	// 		ID: to.Ptr("/subscriptions/34adfa4f-cedf-4dc0-ba29-b6d1a69ab345/resourceGroups/testrg123/providers/Microsoft.Web/sites/sitef6141/managedTrafficConfig/default"),
	// 		Name: to.Ptr("default"),
	// 		Type: to.Ptr("Microsoft.Web/sites/managedTrafficConfig"),
	// 		Properties: &armappservice.ManagedTrafficConfigProperties{
	// 			TrafficMode: to.Ptr(armappservice.SiloFailOverModePassive),
	// 			Endpoints: []*armappservice.EndpointTrafficConfig{
	// 				{
	// 					Region: to.Ptr("eastus"),
	// 					Priority: to.Ptr[int32](1),
	// 				},
	// 				{
	// 					Region: to.Ptr("westus2"),
	// 					Priority: to.Ptr[int32](2),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
