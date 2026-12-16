package armazurestackhci_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhci/v3"
)

// Generated from example definition: 2027-01-01/CreateOrUpdateCapacitySettings.json
func ExampleCapacitySettingsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhci.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewCapacitySettingsClient().BeginCreateOrUpdate(ctx, "test-rg", "myCluster", "default", armazurestackhci.CapacitySetting{
		Properties: &armazurestackhci.CapacitySettingProperties{
			AppliedPolicy: &armazurestackhci.AppliedCapacityPolicy{
				CPUOvercommitRatio:            to.Ptr[float32](1.5),
				FailureDomainReservationCount: to.Ptr[int32](1),
				ReservedNodes: []*string{
					to.Ptr("machine-2"),
				},
				SystemReservationRatio: to.Ptr[float32](0.1),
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
	// res = armazurestackhci.CapacitySettingsClientCreateOrUpdateResponse{
	// 	CapacitySetting: armazurestackhci.CapacitySetting{
	// 		ID: to.Ptr("/subscriptions/fd3c3665-1729-4b7b-9a38-238e83b0f98b/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/clusters/myCluster/capacitySettings/default"),
	// 		Name: to.Ptr("default"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/clusters/capacitySettings"),
	// 		Properties: &armazurestackhci.CapacitySettingProperties{
	// 			AppliedPolicy: &armazurestackhci.AppliedCapacityPolicy{
	// 				CPUOvercommitRatio: to.Ptr[float32](1.5),
	// 				FailureDomainReservationCount: to.Ptr[int32](1),
	// 				ReservedNodes: []*string{
	// 					to.Ptr("machine-2"),
	// 				},
	// 				SystemReservationRatio: to.Ptr[float32](0.1),
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhci.ProvisioningStateSucceeded),
	// 			LastUpdated: to.Ptr(time.Date(2026, time.May, 10, 0, 5, 0, 0, time.UTC)),
	// 		},
	// 		SystemData: &armazurestackhci.SystemData{
	// 			CreatedAt: to.Ptr(time.Date(2026, time.April, 1, 17, 18, 19, 123456700, time.UTC)),
	// 			CreatedBy: to.Ptr("system"),
	// 			CreatedByType: to.Ptr(armazurestackhci.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.May, 10, 0, 5, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armazurestackhci.CreatedByTypeUser),
	// 		},
	// 	},
	// }
}
