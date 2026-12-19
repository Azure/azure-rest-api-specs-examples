package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/CreateOrReplace_Namespace_With_ManagementEndpoints.json
func ExampleNamespacesClient_BeginCreateOrReplace_createOrReplaceANamespaceWithManagementEndpoints() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNamespacesClient().BeginCreateOrReplace(ctx, "myResourceGroup", "adr-namespace-gbk0925-n01", armdeviceregistry.Namespace{
		Location: to.Ptr("North Europe"),
		Properties: &armdeviceregistry.NamespaceProperties{
			Management: &armdeviceregistry.Management{
				Endpoints: map[string]*armdeviceregistry.ManagementEndpoint{
					"customLocation1": {
						EndpointType: to.Ptr("Microsoft.EventGrid/Namespaces"),
						Address:      to.Ptr("eg-for-adr.eastus2-1.ts.eventgrid.azure.net"),
						ScopeID:      to.Ptr("scope-id-for-management-endpoint-1"),
						ResourceID:   to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.EventGrid/Namespaces/eg-for-adr"),
					},
					"customLocation2": {
						EndpointType: to.Ptr("Microsoft.EventGrid/Namespaces"),
						Address:      to.Ptr("eg-for-adr1.eastus2-1.ts.eventgrid.azure.net"),
						ScopeID:      to.Ptr("scope-id-for-management-endpoint-2"),
						ResourceID:   to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.EventGrid/Namespaces/eg-for-adr1"),
					},
				},
			},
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
	// res = armdeviceregistry.NamespacesClientCreateOrReplaceResponse{
	// 	Namespace: armdeviceregistry.Namespace{
	// 		ID: to.Ptr("/subscriptions/00000000-1366-430f-0000-cc873bcf2d27/resourceGroups/gbktestRG/providers/Private.DeviceRegistry/namespaces/adr-namespace-gbk0925-n01"),
	// 		Name: to.Ptr("adr-namespace-gbk0925-n01"),
	// 		Type: to.Ptr("Private.DeviceRegistry/namespaces"),
	// 		Location: to.Ptr("North Europe"),
	// 		Identity: &armdeviceregistry.ManagedServiceIdentity{
	// 			PrincipalID: to.Ptr("00000000-0000-0000-9d20-8a5570c3eb6e"),
	// 			TenantID: to.Ptr("0006f47a-0000-0000-0000-99be82dea000"),
	// 			Type: to.Ptr(armdeviceregistry.ManagedServiceIdentityTypeSystemAssigned),
	// 		},
	// 		SystemData: &armdeviceregistry.SystemData{
	// 			CreatedBy: to.Ptr("00003442-0000-0000-0000-494059220000"),
	// 			CreatedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			CreatedAt: to.Ptr(time.Date(2024, time.September, 25, 23, 41, 41, 859115700, time.UTC)),
	// 			LastModifiedBy: to.Ptr("00003442-0000-0000-0000-494059220000"),
	// 			LastModifiedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2024, time.October, 1, 21, 3, 33, 599319200, time.UTC)),
	// 		},
	// 		Properties: &armdeviceregistry.NamespaceProperties{
	// 			ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateSucceeded),
	// 			Management: &armdeviceregistry.Management{
	// 				Endpoints: map[string]*armdeviceregistry.ManagementEndpoint{
	// 					"customLocation1": &armdeviceregistry.ManagementEndpoint{
	// 						EndpointType: to.Ptr("Microsoft.EventGrid/Namespaces"),
	// 						Address: to.Ptr("eg-for-adr.eastus2-1.ts.eventgrid.azure.net"),
	// 						ScopeID: to.Ptr("scope-id-for-management-endpoint-1"),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.EventGrid/Namespaces/eg-for-adr"),
	// 					},
	// 					"customLocation2": &armdeviceregistry.ManagementEndpoint{
	// 						EndpointType: to.Ptr("Microsoft.EventGrid/Namespaces"),
	// 						Address: to.Ptr("eg-for-adr1.eastus2-1.ts.eventgrid.azure.net"),
	// 						ScopeID: to.Ptr("scope-id-for-management-endpoint-2"),
	// 						ResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.EventGrid/Namespaces/eg-for-adr1"),
	// 					},
	// 				},
	// 			},
	// 			UUID: to.Ptr("09801111-0000-0110-0000-0071e0104000"),
	// 		},
	// 	},
	// }
}
