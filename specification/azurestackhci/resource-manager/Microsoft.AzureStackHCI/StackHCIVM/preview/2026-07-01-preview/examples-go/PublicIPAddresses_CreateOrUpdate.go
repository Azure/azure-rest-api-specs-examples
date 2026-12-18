package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/PublicIPAddresses_CreateOrUpdate.json
func ExamplePublicIPAddressesClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewPublicIPAddressesClient().BeginCreateOrUpdate(ctx, "testrg", "public-ip1", armazurestackhcivm.PublicIPAddress{
		Location: to.Ptr("eastus"),
		Properties: &armazurestackhcivm.PublicIPAddressProperties{
			PublicIPAddressVersion: to.Ptr(armazurestackhcivm.PublicIPAddressTypeIPv4),
			IPAddress:              to.Ptr("10.100.100.4"),
			IPAllocationScope:      to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/logicalNetworks/lnet1"),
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
	// res = armazurestackhcivm.PublicIPAddressesClientCreateOrUpdateResponse{
	// 	PublicIPAddress: armazurestackhcivm.PublicIPAddress{
	// 		Name: to.Ptr("public-ip1"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/publicIPAddresses"),
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/publicIPAddresses/public-ip1"),
	// 		Location: to.Ptr("eastus"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		Properties: &armazurestackhcivm.PublicIPAddressProperties{
	// 			PublicIPAddressVersion: to.Ptr(armazurestackhcivm.PublicIPAddressTypeIPv4),
	// 			IPAddress: to.Ptr("10.100.100.4"),
	// 			IPAllocationScope: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/logicalNetworks/lnet1"),
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
	// 		},
	// 	},
	// }
}
