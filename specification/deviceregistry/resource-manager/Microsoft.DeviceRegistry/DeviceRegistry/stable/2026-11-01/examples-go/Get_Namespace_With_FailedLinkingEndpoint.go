package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/Get_Namespace_With_FailedLinkingEndpoint.json
func ExampleNamespacesClient_Get_getANamespaceWithAFailedLinkingEndpoint() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewNamespacesClient().Get(ctx, "myResourceGroup", "my-namespace", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armdeviceregistry.NamespacesClientGetResponse{
	// 	Namespace: armdeviceregistry.Namespace{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.DeviceRegistry/namespaces/my-namespace"),
	// 		Name: to.Ptr("my-namespace"),
	// 		Type: to.Ptr("Microsoft.DeviceRegistry/namespaces"),
	// 		Location: to.Ptr("eastus"),
	// 		Identity: &armdeviceregistry.ManagedServiceIdentity{
	// 			PrincipalID: to.Ptr("00000000-0000-0000-0000-000000000001"),
	// 			TenantID: to.Ptr("00000000-0000-0000-0000-000000000002"),
	// 			Type: to.Ptr(armdeviceregistry.ManagedServiceIdentityTypeSystemAssigned),
	// 		},
	// 		SystemData: &armdeviceregistry.SystemData{
	// 			CreatedBy: to.Ptr("user@contoso.com"),
	// 			CreatedByType: to.Ptr(armdeviceregistry.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.May, 27, 0, 0, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armdeviceregistry.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.May, 27, 0, 0, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armdeviceregistry.NamespaceProperties{
	// 			ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateFailed),
	// 			UUID: to.Ptr("a1b2c3d4-e5f6-7890-abcd-ef1234567890"),
	// 			Messaging: &armdeviceregistry.Messaging{
	// 				Endpoints: map[string]*armdeviceregistry.MessagingEndpoint{
	// 					"hub-primary": &armdeviceregistry.MessagingEndpoint{
	// 						EndpointType: to.Ptr("Microsoft.Devices/IotHubs"),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Devices/IotHubs/my-hub"),
	// 						InboundCallerIdentity: &armdeviceregistry.InboundCallerIdentity{
	// 							Type: to.Ptr(armdeviceregistry.InboundCallerIdentityTypeSystemAssigned),
	// 						},
	// 						LinkingState: to.Ptr(armdeviceregistry.NamespaceLinkingStateValueFailed),
	// 						LinkingError: &armdeviceregistry.NamespaceLinkingError{
	// 							Code: to.Ptr("LinkInitiateFailed"),
	// 							Message: to.Ptr("The namespace's managed identity is not authorized to link the Hub resource. Grant it access on the resource, then resubmit the request."),
	// 						},
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
