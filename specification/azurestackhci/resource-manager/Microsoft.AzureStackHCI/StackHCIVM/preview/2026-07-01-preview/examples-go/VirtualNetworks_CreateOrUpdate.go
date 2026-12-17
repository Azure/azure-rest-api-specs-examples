package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/VirtualNetworks_CreateOrUpdate.json
func ExampleVirtualNetworksClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewVirtualNetworksClient().BeginCreateOrUpdate(ctx, "test-rg", "test-vnet", armazurestackhcivm.VirtualNetwork{
		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		},
		Properties: &armazurestackhcivm.VirtualNetworkProperties{
			AddressSpace: &armazurestackhcivm.VirtualNetworkAddressSpace{
				AddressPrefixes: []*string{
					to.Ptr("10.0.0.0/24"),
				},
			},
			DhcpOptions: &armazurestackhcivm.VirtualNetworkDhcpOptions{
				DNSServers: []*string{},
			},
		},
		Location: to.Ptr("West US2"),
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
	// res = armazurestackhcivm.VirtualNetworksClientCreateOrUpdateResponse{
	// 	VirtualNetwork: armazurestackhcivm.VirtualNetwork{
	// 		Name: to.Ptr("test-vnet"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/virtualNetworks"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.AzureStackHCI/virtualNetworks/test-vnet"),
	// 		Location: to.Ptr("West US2"),
	// 		Properties: &armazurestackhcivm.VirtualNetworkProperties{
	// 			AddressSpace: &armazurestackhcivm.VirtualNetworkAddressSpace{
	// 				AddressPrefixes: []*string{
	// 					to.Ptr("10.0.0.0/24"),
	// 				},
	// 			},
	// 			DhcpOptions: &armazurestackhcivm.VirtualNetworkDhcpOptions{
	// 				DNSServers: []*string{
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumAccepted),
	// 		},
	// 	},
	// }
}
