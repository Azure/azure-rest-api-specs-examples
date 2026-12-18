package armdeviceregistrysoftwareupdate_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistrysoftwareupdate"
)

// Generated from example definition: 2026-11-02-preview/UpdateInstances_Create.json
func ExampleUpdateInstancesClient_BeginCreate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistrysoftwareupdate.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewUpdateInstancesClient().BeginCreate(ctx, "test-rg", "contoso", armdeviceregistrysoftwareupdate.UpdateInstance{
		Location: to.Ptr("eastus2"),
		Identity: &armdeviceregistrysoftwareupdate.ManagedServiceIdentity{
			Type: to.Ptr(armdeviceregistrysoftwareupdate.ManagedServiceIdentityTypeUserAssigned),
			UserAssignedIdentities: map[string]*armdeviceregistrysoftwareupdate.UserAssignedIdentity{
				"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/contoso-mi": {},
			},
		},
		Properties: &armdeviceregistrysoftwareupdate.UpdateInstanceProperties{},
		Tags: map[string]*string{
			"env": to.Ptr("prod"),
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
	// res = armdeviceregistrysoftwareupdate.UpdateInstancesClientCreateResponse{
	// 	UpdateInstance: armdeviceregistrysoftwareupdate.UpdateInstance{
	// 		Name: to.Ptr("contoso"),
	// 		Type: to.Ptr("Microsoft.DeviceUpdate/updateInstances"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.DeviceUpdate/updateInstances/contoso"),
	// 		Location: to.Ptr("eastus2"),
	// 		Identity: &armdeviceregistrysoftwareupdate.ManagedServiceIdentity{
	// 			Type: to.Ptr(armdeviceregistrysoftwareupdate.ManagedServiceIdentityTypeUserAssigned),
	// 			UserAssignedIdentities: map[string]*armdeviceregistrysoftwareupdate.UserAssignedIdentity{
	// 				"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/test-rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/contoso-mi": &armdeviceregistrysoftwareupdate.UserAssignedIdentity{
	// 					ClientID: to.Ptr("12345678-4321-1234-1234-123456789012"),
	// 					PrincipalID: to.Ptr("12345678-1234-4321-1234-123456789012"),
	// 				},
	// 			},
	// 		},
	// 		Properties: &armdeviceregistrysoftwareupdate.UpdateInstanceProperties{
	// 			ProvisioningState: to.Ptr(armdeviceregistrysoftwareupdate.ProvisioningStateAccepted),
	// 			ServiceAddress: to.Ptr("contoso.api.adu.microsoft.com"),
	// 		},
	// 		Tags: map[string]*string{
	// 			"env": to.Ptr("prod"),
	// 		},
	// 	},
	// }
}
