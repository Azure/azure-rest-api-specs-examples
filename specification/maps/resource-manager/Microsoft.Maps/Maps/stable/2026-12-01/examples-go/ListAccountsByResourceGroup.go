package armmaps_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/maps/armmaps/v2"
)

// Generated from example definition: 2026-12-01/ListAccountsByResourceGroup.json
func ExampleAccountsClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmaps.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewAccountsClient().NewListByResourceGroupPager("myResourceGroup", nil)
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
		// page = armmaps.AccountsClientListByResourceGroupResponse{
		// 	Accounts: armmaps.Accounts{
		// 		Value: []*armmaps.Account{
		// 			{
		// 				Name: to.Ptr("myMapsAccount2"),
		// 				Type: to.Ptr("Microsoft.Maps/accounts"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Maps/accounts/myMapsAccount2"),
		// 				Kind: to.Ptr(armmaps.KindGen2),
		// 				Location: to.Ptr("eastus"),
		// 				Properties: &armmaps.AccountProperties{
		// 					DisableLocalAuth: to.Ptr(false),
		// 					ProvisioningState: to.Ptr(armmaps.ResourceProvisioningStateSucceeded),
		// 					UniqueID: to.Ptr("b2e763e6-d6f3-4858-9e2b-7cf8df85c593"),
		// 				},
		// 				SKU: &armmaps.SKU{
		// 					Name: to.Ptr(armmaps.NameG2),
		// 					Tier: to.Ptr("Standard"),
		// 				},
		// 				Tags: map[string]*string{
		// 					"environment": to.Ptr("production"),
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("myMapsAccount"),
		// 				Type: to.Ptr("Microsoft.Maps/accounts"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Maps/accounts/myMapsAccount"),
		// 				Kind: to.Ptr(armmaps.KindGen2),
		// 				Location: to.Ptr("eastus"),
		// 				Properties: &armmaps.AccountProperties{
		// 					DisableLocalAuth: to.Ptr(true),
		// 					ProvisioningState: to.Ptr(armmaps.ResourceProvisioningStateSucceeded),
		// 					UniqueID: to.Ptr("b2e763e6-d6f3-4858-9e2b-7cf8df85c592"),
		// 				},
		// 				SKU: &armmaps.SKU{
		// 					Name: to.Ptr(armmaps.NameG2),
		// 					Tier: to.Ptr("Standard"),
		// 				},
		// 				Tags: map[string]*string{
		// 					"environment": to.Ptr("production"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
