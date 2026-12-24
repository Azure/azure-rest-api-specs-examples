package armnetwork_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/network/armnetwork/v13"
)

// Generated from example definition: 2026-07-01/NetworkSecurityPerimeterGetGeoLinked.json
func ExampleSecurityPerimetersClient_Get_getAGeoLinkedNetworkSecurityPerimeter() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armnetwork.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewSecurityPerimetersClient().Get(ctx, "rg1", "nsp2", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armnetwork.SecurityPerimetersClientGetResponse{
	// 	SecurityPerimeter: armnetwork.SecurityPerimeter{
	// 		Name: to.Ptr("nsp2"),
	// 		Type: to.Ptr("Microsoft.Network/networkSecurityPerimeters"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/nsp2"),
	// 		Location: to.Ptr("westus2"),
	// 		Properties: &armnetwork.SecurityPerimeterProperties{
	// 			PerimeterGUID: to.Ptr("00000000-0000-0000-0000-000000000004"),
	// 			ProvisioningState: to.Ptr(armnetwork.NspProvisioningStateSucceeded),
	// 			CreateMode: to.Ptr(armnetwork.NspCreateModeGeoLinkedPerimeter),
	// 			RemotePerimeterID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/nsp1"),
	// 		},
	// 		SystemData: &armnetwork.SystemData{
	// 			CreatedAt: to.Ptr(time.Date(2026, time.July, 1, 18, 7, 36, 344671300, time.UTC)),
	// 			CreatedBy: to.Ptr("user"),
	// 			CreatedByType: to.Ptr(armnetwork.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.July, 1, 18, 7, 36, 344671300, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user"),
	// 			LastModifiedByType: to.Ptr(armnetwork.CreatedByTypeUser),
	// 		},
	// 		Tags: map[string]*string{
	// 		},
	// 	},
	// }
}
