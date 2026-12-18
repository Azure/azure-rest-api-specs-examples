package armfrontdoor_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/frontdoor/armfrontdoor/v2"
)

// Generated from example definition: 2026-04-01/NetworkExperimentListByResourceGroupProfiles.json
func ExampleNetworkExperimentProfilesClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armfrontdoor.NewClientFactory("subid", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewNetworkExperimentProfilesClient().NewListByResourceGroupPager("MyResourceGroup", nil)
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
		// page = armfrontdoor.NetworkExperimentProfilesClientListByResourceGroupResponse{
		// 	ProfileList: armfrontdoor.ProfileList{
		// 		Value: []*armfrontdoor.Profile{
		// 			{
		// 				Name: to.Ptr("MyProfile"),
		// 				Type: to.Ptr("Microsoft.Network/NetworkExperimentprofiles"),
		// 				ID: to.Ptr("/subscriptions/subid/resourceGroups/MyResourceGroup/providers/Microsoft.Network/NetworkExperimentProfiles/"),
		// 				Location: to.Ptr("WestUs"),
		// 				Properties: &armfrontdoor.ProfileProperties{
		// 					EnabledState: to.Ptr(armfrontdoor.StateEnabled),
		// 					ResourceState: to.Ptr(armfrontdoor.NetworkExperimentResourceStateCreating),
		// 				},
		// 				Tags: map[string]*string{
		// 					"key1": to.Ptr("value1"),
		// 					"key2": to.Ptr("value2"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
