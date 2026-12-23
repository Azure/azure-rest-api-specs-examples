package armdatatransfer_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/datatransfer/armdatatransfer"
)

// Generated from example definition: 2026-06-29-preview/listTransferFlowsByPipeline.json
func ExamplePipelinesClient_NewListTransferFlowsPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdatatransfer.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewPipelinesClient().NewListTransferFlowsPager("testRG", "testPipeline", &armdatatransfer.PipelinesClientListTransferFlowsOptions{
		Body: &armdatatransfer.ListTransferFlowsByPipelineRequestBody{
			Flows: &armdatatransfer.ListTransferFlowsRequestBody{
				Status: to.Ptr(armdatatransfer.CommonTransferFlowStatusEnabled),
				DataClassTypes: []*armdatatransfer.DataClassType{
					to.Ptr(armdatatransfer.DataClassTypeFiles),
					to.Ptr(armdatatransfer.DataClassTypeMessaging),
				},
			},
		}})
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
		// page = armdatatransfer.PipelinesClientListTransferFlowsResponse{
		// 	ListTransferFlowsByPipelineResult: armdatatransfer.ListTransferFlowsByPipelineResult{
		// 		Value: []*armdatatransfer.TransferFlowSummary{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/storageTransferFlows/testStorageTransferFlow"),
		// 				Status: to.Ptr(armdatatransfer.CommonTransferFlowStatusEnabled),
		// 				TransferRole: to.Ptr(armdatatransfer.TransferRoleSource),
		// 				FlowProfileName: to.Ptr("flowProfileName"),
		// 				RemoteTransferFlowResourceID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/remoteRG/providers/Microsoft.AzureDataTransfer/storageTransferFlows/remoteStorageTransferFlow"),
		// 				DataResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.Storage/storageAccounts/testsa/blobServices/default/containers/testcontainer"),
		// 				Requestor: to.Ptr("user@contoso.com"),
		// 				Pipeline: to.Ptr("testPipeline"),
		// 				DataClassType: to.Ptr(armdatatransfer.DataClassTypeFiles),
		// 				TenantID: to.Ptr("72f988bf-86f1-41af-91ab-2d7cd011db47"),
		// 			},
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/messagingTransferFlows/testMessagingTransferFlow"),
		// 				Status: to.Ptr(armdatatransfer.CommonTransferFlowStatusAwaitingApproval),
		// 				TransferRole: to.Ptr(armdatatransfer.TransferRoleSource),
		// 				FlowProfileName: to.Ptr("flowProfileName"),
		// 				RemoteTransferFlowResourceID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/remoteRG/providers/Microsoft.AzureDataTransfer/messagingTransferFlows/remoteMessagingTransferFlow"),
		// 				DataResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.ServiceBus/namespaces/testnamespace/queues/testqueue"),
		// 				Requestor: to.Ptr("user@contoso.com"),
		// 				Pipeline: to.Ptr("testPipeline"),
		// 				DataClassType: to.Ptr(armdatatransfer.DataClassTypeMessaging),
		// 				TenantID: to.Ptr("72f988bf-86f1-41af-91ab-2d7cd011db47"),
		// 			},
		// 		},
		// 		NextLink: to.Ptr("https://management.azure.com/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/pipelines/testPipeline/listTransferFlows?api-version=2026-06-29-preview&$skipToken=abc123"),
		// 	},
		// }
	}
}
