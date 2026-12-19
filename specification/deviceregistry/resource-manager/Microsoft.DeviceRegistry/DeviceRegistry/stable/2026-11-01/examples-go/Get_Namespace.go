package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/Get_Namespace.json
func ExampleNamespacesClient_Get_getANamespace() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewNamespacesClient().Get(ctx, "myResourceGroup", "mynamespace", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armdeviceregistry.NamespacesClientGetResponse{
	// 	Namespace: armdeviceregistry.Namespace{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.DeviceRegistry/namespaces/mynamespace"),
	// 		Name: to.Ptr("mynamespace"),
	// 		Type: to.Ptr("Microsoft.DeviceRegistry/namespaces"),
	// 		Location: to.Ptr("northeurope"),
	// 		Identity: &armdeviceregistry.ManagedServiceIdentity{
	// 			PrincipalID: to.Ptr("00000000-8c07-4d9f-822d-3348a09f72c2"),
	// 			TenantID: to.Ptr("00000000-0000-0000-0000-99be82dea000"),
	// 			Type: to.Ptr(armdeviceregistry.ManagedServiceIdentityTypeSystemAssigned),
	// 		},
	// 		SystemData: &armdeviceregistry.SystemData{
	// 			CreatedBy: to.Ptr("00003442-0000-0000-0000-494059220000"),
	// 			CreatedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			CreatedAt: to.Ptr(time.Date(2024, time.October, 1, 21, 39, 27, 705044700, time.UTC)),
	// 			LastModifiedBy: to.Ptr("00003442-0000-0000-0000-494059220000"),
	// 			LastModifiedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2024, time.October, 1, 21, 39, 27, 705044700, time.UTC)),
	// 		},
	// 		Properties: &armdeviceregistry.NamespaceProperties{
	// 			UUID: to.Ptr("00000000-6971-4c90-a7a9-99be82dea167"),
	// 			Messaging: &armdeviceregistry.Messaging{
	// 				Endpoints: map[string]*armdeviceregistry.MessagingEndpoint{
	// 					"myPrimaryIotHubEndpoint": &armdeviceregistry.MessagingEndpoint{
	// 						EndpointType: to.Ptr("Microsoft.Devices/IotHubs"),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Devices/IotHubs/myIotHub1"),
	// 						InboundCallerIdentity: &armdeviceregistry.InboundCallerIdentity{
	// 							Type: to.Ptr(armdeviceregistry.InboundCallerIdentityTypeSystemAssigned),
	// 						},
	// 						LinkingState: to.Ptr(armdeviceregistry.NamespaceLinkingStateValueSucceeded),
	// 						Address: to.Ptr("myIotHub1.service.azure-devices.net"),
	// 						DeviceAddress: to.Ptr("myIotHub1.device.azure-devices.net"),
	// 						Provisioning: &armdeviceregistry.MessagingEndpointProvisioning{
	// 							Availability: to.Ptr(armdeviceregistry.MessagingEndpointAvailabilityAvailable),
	// 							AllocationWeight: to.Ptr[int32](1),
	// 						},
	// 					},
	// 					"mySecondaryIotHubEndpoint": &armdeviceregistry.MessagingEndpoint{
	// 						EndpointType: to.Ptr("Microsoft.Devices/IotHubs"),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Devices/IotHubs/myIotHub2"),
	// 						InboundCallerIdentity: &armdeviceregistry.InboundCallerIdentity{
	// 							Type: to.Ptr(armdeviceregistry.InboundCallerIdentityTypeUserAssigned),
	// 							UserAssignedIdentity: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/myAdrCallerUami"),
	// 						},
	// 						LinkingState: to.Ptr(armdeviceregistry.NamespaceLinkingStateValueSucceeded),
	// 						Address: to.Ptr("myIotHub2.service.azure-devices.net"),
	// 						DeviceAddress: to.Ptr("myIotHub2.device.azure-devices.net"),
	// 						Provisioning: &armdeviceregistry.MessagingEndpointProvisioning{
	// 							Availability: to.Ptr(armdeviceregistry.MessagingEndpointAvailabilityAvailable),
	// 							AllocationWeight: to.Ptr[int32](1),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			Provisioning: &armdeviceregistry.NamespaceProvisioning{
	// 				Endpoints: map[string]*armdeviceregistry.ProvisioningEndpoint{
	// 					"myDpsEndpoint": &armdeviceregistry.ProvisioningEndpoint{
	// 						EndpointType: to.Ptr(armdeviceregistry.ProvisioningEndpointTypeDPS),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Devices/provisioningServices/myDps"),
	// 						InboundCallerIdentity: &armdeviceregistry.InboundCallerIdentity{
	// 							Type: to.Ptr(armdeviceregistry.InboundCallerIdentityTypeUserAssigned),
	// 							UserAssignedIdentity: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/myAdrCallerUami"),
	// 						},
	// 						LinkingState: to.Ptr(armdeviceregistry.NamespaceLinkingStateValueSucceeded),
	// 					},
	// 				},
	// 			},
	// 			Management: &armdeviceregistry.Management{
	// 				Endpoints: map[string]*armdeviceregistry.ManagementEndpoint{
	// 					"myManagementEndpoint": &armdeviceregistry.ManagementEndpoint{
	// 						EndpointType: to.Ptr("Microsoft.EventGrid/Namespaces"),
	// 						Address: to.Ptr("eg-for-adr.eastus2-1.ts.eventgrid.azure.net"),
	// 						ScopeID: to.Ptr("scope-id-for-management-endpoint-1"),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.EventGrid/Namespaces/eg-for-adr"),
	// 					},
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
