package armdatatransfer_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/datatransfer/armdatatransfer"
)

// Generated from example definition: 2026-06-29-preview/createOrUpdateStorageTransferFlow.json
func ExampleStorageTransferFlowsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdatatransfer.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewStorageTransferFlowsClient().BeginCreateOrUpdate(ctx, "testRG", "testStorageTransferFlow", armdatatransfer.StorageTransferFlow{
		Location: to.Ptr("eastus"),
		Tags: map[string]*string{
			"key1": to.Ptr("value1"),
		},
		Properties: &armdatatransfer.StorageTransferFlowProperties{
			Pipeline:                     to.Ptr("testPipeline"),
			TransferRole:                 to.Ptr(armdatatransfer.TransferRoleSource),
			RemoteTransferFlowResourceID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/remoteRG/providers/Microsoft.AzureDataTransfer/storageTransferFlows/remoteStorageTransferFlow"),
			FlowProfileName:              to.Ptr("flowProfileName"),
			StorageDataResourceID:        to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.Storage/storageAccounts/testsa/blobServices/default/containers/testcontainer"),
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
	// res = armdatatransfer.StorageTransferFlowsClientCreateOrUpdateResponse{
	// 	StorageTransferFlow: armdatatransfer.StorageTransferFlow{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/storageTransferFlows/testStorageTransferFlow"),
	// 		Name: to.Ptr("testStorageTransferFlow"),
	// 		Type: to.Ptr("Microsoft.AzureDataTransfer/storageTransferFlows"),
	// 		Location: to.Ptr("eastus"),
	// 		Tags: map[string]*string{
	// 			"key1": to.Ptr("value1"),
	// 		},
	// 		Properties: &armdatatransfer.StorageTransferFlowProperties{
	// 			Pipeline: to.Ptr("testPipeline"),
	// 			FlowID: to.Ptr("6f2c41a5-6e29-4c40-a033-b4de81d4a681"),
	// 			TransferRole: to.Ptr(armdatatransfer.TransferRoleSource),
	// 			RemoteTransferFlowResourceID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/remoteRG/providers/Microsoft.AzureDataTransfer/storageTransferFlows/remoteStorageTransferFlow"),
	// 			Status: to.Ptr(armdatatransfer.CommonTransferFlowStatusAwaitingApproval),
	// 			FlowProfileName: to.Ptr("flowProfileName"),
	// 			ProvisioningState: to.Ptr(armdatatransfer.ProvisioningStateSucceeded),
	// 			StorageDataResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.Storage/storageAccounts/testsa/blobServices/default/containers/testcontainer"),
	// 		},
	// 	},
	// }
}
