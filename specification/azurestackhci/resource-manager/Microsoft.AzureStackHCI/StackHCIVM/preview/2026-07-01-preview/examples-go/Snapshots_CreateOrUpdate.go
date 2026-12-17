package armazurestackhcivm_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/azurestackhci/armazurestackhcivm"
)

// Generated from example definition: 2026-07-01-preview/Snapshots_CreateOrUpdate.json
func ExampleSnapshotsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armazurestackhcivm.NewClientFactory("fd3c3665-1729-4b7b-9a38-238e83b0f98b", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSnapshotsClient().BeginCreateOrUpdate(ctx, "test-rg", "test-snapshot", armazurestackhcivm.Snapshot{
		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
			Name: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
		},
		Location: to.Ptr("West US2"),
		Tags: map[string]*string{
			"environment": to.Ptr("test"),
		},
		Properties: &armazurestackhcivm.SnapshotProperties{
			CreationData: &armazurestackhcivm.CreationData{
				CreateOption:     to.Ptr(armazurestackhcivm.DiskCreateOptionCopy),
				SourceResourceID: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/virtualHardDisks/source-vhd"),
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
	// res = armazurestackhcivm.SnapshotsClientCreateOrUpdateResponse{
	// 	Snapshot: armazurestackhcivm.Snapshot{
	// 		Name: to.Ptr("test-snapshot"),
	// 		Type: to.Ptr("Microsoft.AzureStackHCI/snapshots"),
	// 		ExtendedLocation: &armazurestackhcivm.ExtendedLocation{
	// 			Name: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/dogfoodarc/providers/Microsoft.ExtendedLocation/customLocations/dogfood-location"),
	// 			Type: to.Ptr(armazurestackhcivm.ExtendedLocationTypesCustomLocation),
	// 		},
	// 		ID: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/snapshots/test-snapshot"),
	// 		Location: to.Ptr("West US2"),
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("test"),
	// 		},
	// 		Properties: &armazurestackhcivm.SnapshotProperties{
	// 			CreationData: &armazurestackhcivm.CreationData{
	// 				CreateOption: to.Ptr(armazurestackhcivm.DiskCreateOptionCopy),
	// 				SourceResourceID: to.Ptr("/subscriptions/a95612cb-f1fa-4daa-a4fd-272844fa512c/resourceGroups/test-rg/providers/Microsoft.AzureStackHCI/virtualHardDisks/source-vhd"),
	// 				SourceUniqueID: to.Ptr("b99c94ca-e43d-4282-9c78-84d58e5ce81a"),
	// 			},
	// 			ProvisioningState: to.Ptr(armazurestackhcivm.ProvisioningStateEnumSucceeded),
	// 			TimeCreated: to.Ptr(time.Date(2023, time.November, 15, 10, 30, 0, 0, time.UTC)),
	// 			DiskSizeBytes: to.Ptr[int64](68719476736),
	// 			UniqueID: to.Ptr("f9e8d7c6-b5a4-9382-7160-5948372615a3"),
	// 			Status: &armazurestackhcivm.SnapshotStatus{
	// 				ProvisioningStatus: &armazurestackhcivm.SnapshotStatusProvisioningStatus{
	// 					Status: to.Ptr(armazurestackhcivm.StatusSucceeded),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
