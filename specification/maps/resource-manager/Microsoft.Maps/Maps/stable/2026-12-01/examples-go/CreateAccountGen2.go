package armmaps_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/maps/armmaps/v2"
)

// Generated from example definition: 2026-12-01/CreateAccountGen2.json
func ExampleAccountsClient_BeginCreateOrUpdate_createGen2Account() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmaps.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewAccountsClient().BeginCreateOrUpdate(ctx, "myResourceGroup", "myMapsAccount", armmaps.Account{
		Kind:     to.Ptr(armmaps.KindGen2),
		Location: to.Ptr("eastus"),
		Properties: &armmaps.AccountProperties{
			Cors: &armmaps.CorsRules{
				CorsRules: []*armmaps.CorsRule{
					{
						AllowedOrigins: []*string{
							to.Ptr("http://www.contoso.com"),
							to.Ptr("http://www.fabrikam.com"),
						},
					},
				},
			},
			DisableLocalAuth: to.Ptr(true),
			Locations: []*armmaps.LocationsItem{
				{
					LocationName: to.Ptr("northeurope"),
				},
			},
		},
		SKU: &armmaps.SKU{
			Name: to.Ptr(armmaps.NameG2),
		},
		Tags: map[string]*string{
			"environment": to.Ptr("production"),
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
	// res = armmaps.AccountsClientCreateOrUpdateResponse{
	// 	Account: armmaps.Account{
	// 		Name: to.Ptr("myMapsAccount"),
	// 		Type: to.Ptr("Microsoft.Maps/accounts"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Maps/accounts/myMapsAccount"),
	// 		Kind: to.Ptr(armmaps.KindGen2),
	// 		Location: to.Ptr("eastus"),
	// 		Properties: &armmaps.AccountProperties{
	// 			Cors: &armmaps.CorsRules{
	// 				CorsRules: []*armmaps.CorsRule{
	// 					{
	// 						AllowedOrigins: []*string{
	// 							to.Ptr("http://www.contoso.com"),
	// 							to.Ptr("http://www.fabrikam.com"),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			DisableLocalAuth: to.Ptr(true),
	// 			Locations: []*armmaps.LocationsItem{
	// 				{
	// 					LocationName: to.Ptr("northeurope"),
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armmaps.ResourceProvisioningStateSucceeded),
	// 			UniqueID: to.Ptr("b2e763e6-d6f3-4858-9e2b-7cf8df85c593"),
	// 		},
	// 		SKU: &armmaps.SKU{
	// 			Name: to.Ptr(armmaps.NameG2),
	// 			Tier: to.Ptr("Standard"),
	// 		},
	// 		SystemData: &armmaps.SystemData{
	// 			CreatedAt: to.Ptr(time.Date(2021, time.July, 2, 1, 1, 1, 107505600, time.UTC)),
	// 			CreatedBy: to.Ptr("8f4c2d2a-7c67-4f65-9f8a-2a9a14345678"),
	// 			CreatedByType: to.Ptr(armmaps.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2021, time.July, 2, 1, 1, 1, 107505600, time.UTC)),
	// 			LastModifiedBy: to.Ptr("9a5d3e3b-8d78-4a76-af9b-3bab25456789"),
	// 			LastModifiedByType: to.Ptr(armmaps.CreatedByTypeApplication),
	// 		},
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("production"),
	// 		},
	// 	},
	// }
}
