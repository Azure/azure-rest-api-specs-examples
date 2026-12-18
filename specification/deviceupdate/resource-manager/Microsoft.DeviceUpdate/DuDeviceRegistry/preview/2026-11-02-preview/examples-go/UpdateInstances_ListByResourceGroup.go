package armdeviceregistrysoftwareupdate_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistrysoftwareupdate"
)

// Generated from example definition: 2026-11-02-preview/UpdateInstances_ListByResourceGroup.json
func ExampleUpdateInstancesClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistrysoftwareupdate.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewUpdateInstancesClient().NewListByResourceGroupPager("test-rg", nil)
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
		// page = armdeviceregistrysoftwareupdate.UpdateInstancesClientListByResourceGroupResponse{
		// 	UpdateInstanceListResult: armdeviceregistrysoftwareupdate.UpdateInstanceListResult{
		// 		Value: []*armdeviceregistrysoftwareupdate.UpdateInstance{
		// 			{
		// 				Name: to.Ptr("contoso"),
		// 				Type: to.Ptr("Microsoft.DeviceUpdate/updateInstances"),
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.DeviceUpdate/updateInstances/contoso"),
		// 				Location: to.Ptr("eastus2"),
		// 				Identity: &armdeviceregistrysoftwareupdate.ManagedServiceIdentity{
		// 					Type: to.Ptr(armdeviceregistrysoftwareupdate.ManagedServiceIdentityTypeUserAssigned),
		// 					UserAssignedIdentities: map[string]*armdeviceregistrysoftwareupdate.UserAssignedIdentity{
		// 						"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/contoso-mi": &armdeviceregistrysoftwareupdate.UserAssignedIdentity{
		// 							ClientID: to.Ptr("12345678-4321-1234-1234-123456789012"),
		// 							PrincipalID: to.Ptr("12345678-1234-4321-1234-123456789012"),
		// 						},
		// 					},
		// 				},
		// 				Properties: &armdeviceregistrysoftwareupdate.UpdateInstanceProperties{
		// 					ProvisioningState: to.Ptr(armdeviceregistrysoftwareupdate.ProvisioningStateSucceeded),
		// 					ServiceAddress: to.Ptr("contoso.api.adu.microsoft.com"),
		// 				},
		// 				Tags: map[string]*string{
		// 					"env": to.Ptr("prod"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
