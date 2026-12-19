package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/CreateOrReplace_NamespaceDiscoveredDevice.json
func ExampleNamespaceDiscoveredDevicesClient_BeginCreateOrReplace() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNamespaceDiscoveredDevicesClient().BeginCreateOrReplace(ctx, "myResourceGroup", "my-namespace-1", "my-discovereddevice-1", armdeviceregistry.NamespaceDiscoveredDevice{
		Location: to.Ptr("West Europe"),
		ExtendedLocation: &armdeviceregistry.ExtendedLocation{
			Type: to.Ptr("CustomLocation"),
			Name: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourcegroups/myResourceGroup/providers/microsoft.extendedlocation/customlocations/location1"),
		},
		Tags: map[string]*string{
			"site": to.Ptr("building-1"),
		},
		Properties: &armdeviceregistry.NamespaceDiscoveredDeviceProperties{
			Endpoints: &armdeviceregistry.DiscoveredMessagingEndpoints{
				Outbound: &armdeviceregistry.DiscoveredOutboundEndpoints{
					Assigned: map[string]*armdeviceregistry.DeviceMessagingEndpoint{
						"eventGridEndpoint": {
							EndpointType: to.Ptr("Microsoft.Devices"),
							Address:      to.Ptr("https://myeventgridtopic.westeurope-1.eventgrid.azure.net/api/events"),
						},
					},
				},
			},
			DiscoveryID: to.Ptr("discoveryId1"),
			Version:     to.Ptr[int64](1),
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
	// res = armdeviceregistry.NamespaceDiscoveredDevicesClientCreateOrReplaceResponse{
	// 	NamespaceDiscoveredDevice: armdeviceregistry.NamespaceDiscoveredDevice{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.DeviceRegistry/namespaces/my-namespace-1/discoveredDevices/my-discovereddevice-1"),
	// 		Name: to.Ptr("my-discovereddevice-1"),
	// 		Type: to.Ptr("Microsoft.DeviceRegistry/namespaces/discoveredDevices"),
	// 		Location: to.Ptr("West Europe"),
	// 		ExtendedLocation: &armdeviceregistry.ExtendedLocation{
	// 			Type: to.Ptr("CustomLocation"),
	// 			Name: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourcegroups/myResourceGroup/providers/microsoft.extendedlocation/customlocations/location1"),
	// 		},
	// 		Tags: map[string]*string{
	// 			"site": to.Ptr("building-1"),
	// 		},
	// 		SystemData: &armdeviceregistry.SystemData{
	// 			CreatedBy: to.Ptr("2ta23112-4596-44ff-b773-19405922bfc1"),
	// 			CreatedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			CreatedAt: to.Ptr(time.Date(2022, time.November, 16, 0, 36, 43, 251689900, time.UTC)),
	// 			LastModifiedBy: to.Ptr("2ta23112-4596-44ff-b773-19405922bfc1"),
	// 			LastModifiedByType: to.Ptr(armdeviceregistry.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2022, time.November, 16, 1, 37, 16, 92279300, time.UTC)),
	// 		},
	// 		Properties: &armdeviceregistry.NamespaceDiscoveredDeviceProperties{
	// 			Endpoints: &armdeviceregistry.DiscoveredMessagingEndpoints{
	// 				Outbound: &armdeviceregistry.DiscoveredOutboundEndpoints{
	// 					Assigned: map[string]*armdeviceregistry.DeviceMessagingEndpoint{
	// 						"eventGridEndpoint": &armdeviceregistry.DeviceMessagingEndpoint{
	// 							EndpointType: to.Ptr("Microsoft.Devices"),
	// 							Address: to.Ptr("https://myeventgridtopic.westeurope-1.eventgrid.azure.net/api/events"),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			DiscoveryID: to.Ptr("discoveryId1"),
	// 			Version: to.Ptr[int64](1),
	// 			ProvisioningState: to.Ptr(armdeviceregistry.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
