package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/PublicIPAddresses_ListByResourceGroup.json
func ExamplePublicIPAddressesClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewPublicIPAddressesClient().NewListByResourceGroupPager("testrg", nil)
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
		// page = armazurestackhcivm.PublicIPAddressesClientListByResourceGroupResponse{
		// 	PublicIPAddressListResult: armazurestackhcivm.PublicIPAddressListResult{
		// 		Value: []*armazurestackhcivm.PublicIPAddress{
		// 			{
		// 				Name: to.Ptr("publicip1"),
		// 				Type: to.Ptr("Microsoft.AzureStackHCI/publicIPAddresses"),
		// 				ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/publicIPAddresses/publicip1"),
		// 				Location: to.Ptr("westus"),
		// 				ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
		// 					Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
		// 					Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		// 				},
		// 				Properties: &armazurestackhcivm.PublicIPAddressProperties{
		// 					PublicIPAddressVersion: to.Ptr(armazurestackhcivm.PublicIPAddressTypeIPv4),
		// 					IPAddress: to.Ptr("10.100.100.4"),
		// 					IPAllocationScope: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/logicalNetworks/lnet1"),
		// 					ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("publicip3"),
		// 				Type: to.Ptr("Microsoft.AzureStackHCI/publicIPAddresses"),
		// 				ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/publicIPAddresses/publicip3"),
		// 				Location: to.Ptr("westus"),
		// 				ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
		// 					Name: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
		// 					Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		// 				},
		// 				Properties: &armazurestackhcivm.PublicIPAddressProperties{
		// 					PublicIPAddressVersion: to.Ptr(armazurestackhcivm.PublicIPAddressTypeIPv4),
		// 					IPAddress: to.Ptr("10.100.100.5"),
		// 					IPAllocationScope: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/testrg/providers/Microsoft.AzureStackHCI/logicalNetworks/lnet1"),
		// 					ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
