package armnetwork_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v13"
)

// Generated from example definition: 2026-07-01/NetworkSecurityPerimeterList.json
func ExampleSecurityPerimetersClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armnetwork.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewSecurityPerimetersClient().NewListPager("rg1", nil)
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
		// page = armnetwork.SecurityPerimetersClientListResponse{
		// 	SecurityPerimeterListResult: armnetwork.SecurityPerimeterListResult{
		// 		NextLink: to.Ptr("https://management.azure.com/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters?api-version=2025-07-01&$skipToken=10"),
		// 		Value: []*armnetwork.SecurityPerimeter{
		// 			{
		// 				Name: to.Ptr("testNSP1"),
		// 				Type: to.Ptr("Microsoft.Network/networkSecurityPerimeters"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/testNSP1"),
		// 				Location: to.Ptr("East US 2 EUAP"),
		// 				Properties: &armnetwork.SecurityPerimeterProperties{
		// 					PerimeterGUID: to.Ptr("guid"),
		// 					ProvisioningState: to.Ptr(armnetwork.NspProvisioningStateSucceeded),
		// 					CreateMode: to.Ptr(armnetwork.NspCreateModeDefault),
		// 					RemotePerimeterID: to.Ptr(""),
		// 				},
		// 				SystemData: &armnetwork.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2024, time.February, 7, 18, 7, 36, 344671300, time.UTC)),
		// 					CreatedBy: to.Ptr("user"),
		// 					CreatedByType: to.Ptr(armnetwork.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2024, time.February, 7, 18, 7, 36, 344671300, time.UTC)),
		// 					LastModifiedBy: to.Ptr("user"),
		// 					LastModifiedByType: to.Ptr(armnetwork.CreatedByTypeUser),
		// 				},
		// 				Tags: map[string]*string{
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("testNSP2"),
		// 				Type: to.Ptr("Microsoft.Network/networkSecurityPerimeters"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/testNSP2"),
		// 				Location: to.Ptr("East US 2 EUAP"),
		// 				Properties: &armnetwork.SecurityPerimeterProperties{
		// 					PerimeterGUID: to.Ptr("guid"),
		// 					ProvisioningState: to.Ptr(armnetwork.NspProvisioningStateSucceeded),
		// 					CreateMode: to.Ptr(armnetwork.NspCreateModeDefault),
		// 					RemotePerimeterID: to.Ptr(""),
		// 				},
		// 				SystemData: &armnetwork.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2024, time.February, 7, 18, 7, 36, 344671300, time.UTC)),
		// 					CreatedBy: to.Ptr("user"),
		// 					CreatedByType: to.Ptr(armnetwork.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2024, time.February, 7, 18, 7, 36, 344671300, time.UTC)),
		// 					LastModifiedBy: to.Ptr("user"),
		// 					LastModifiedByType: to.Ptr(armnetwork.CreatedByTypeUser),
		// 				},
		// 				Tags: map[string]*string{
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("testNSP3"),
		// 				Type: to.Ptr("Microsoft.Network/networkSecurityPerimeters"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/testNSP3"),
		// 				Location: to.Ptr("West US 2"),
		// 				Properties: &armnetwork.SecurityPerimeterProperties{
		// 					PerimeterGUID: to.Ptr("guid"),
		// 					ProvisioningState: to.Ptr(armnetwork.NspProvisioningStateSucceeded),
		// 					CreateMode: to.Ptr(armnetwork.NspCreateModeGeoLinkedPerimeter),
		// 					RemotePerimeterID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/testNSP1"),
		// 				},
		// 				SystemData: &armnetwork.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2026, time.July, 1, 18, 7, 36, 344671300, time.UTC)),
		// 					CreatedBy: to.Ptr("user"),
		// 					CreatedByType: to.Ptr(armnetwork.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2026, time.July, 1, 18, 7, 36, 344671300, time.UTC)),
		// 					LastModifiedBy: to.Ptr("user"),
		// 					LastModifiedByType: to.Ptr(armnetwork.CreatedByTypeUser),
		// 				},
		// 				Tags: map[string]*string{
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
