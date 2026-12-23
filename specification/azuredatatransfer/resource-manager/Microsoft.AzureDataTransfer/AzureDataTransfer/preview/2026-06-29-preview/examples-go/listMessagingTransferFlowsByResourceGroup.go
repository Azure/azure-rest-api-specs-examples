package armdatatransfer_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/datatransfer/armdatatransfer"
)

// Generated from example definition: 2026-06-29-preview/listMessagingTransferFlowsByResourceGroup.json
func ExampleMessagingTransferFlowsClient_NewListByResourceGroupPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdatatransfer.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewMessagingTransferFlowsClient().NewListByResourceGroupPager("testRG", nil)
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
		// page = armdatatransfer.MessagingTransferFlowsClientListByResourceGroupResponse{
		// 	MessagingTransferFlowListResult: armdatatransfer.MessagingTransferFlowListResult{
		// 		Value: []*armdatatransfer.MessagingTransferFlow{
		// 			{
		// 				ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.AzureDataTransfer/messagingTransferFlows/testMessagingTransferFlow"),
		// 				Name: to.Ptr("testMessagingTransferFlow"),
		// 				Type: to.Ptr("Microsoft.AzureDataTransfer/messagingTransferFlows"),
		// 				Location: to.Ptr("eastus"),
		// 				Tags: map[string]*string{
		// 					"key1": to.Ptr("value1"),
		// 				},
		// 				Properties: &armdatatransfer.MessagingTransferFlowProperties{
		// 					Pipeline: to.Ptr("testPipeline"),
		// 					FlowID: to.Ptr("6f2c41a5-6e29-4c40-a033-b4de81d4a681"),
		// 					TransferRole: to.Ptr(armdatatransfer.TransferRoleSource),
		// 					RemoteTransferFlowResourceID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/remoteRG/providers/Microsoft.AzureDataTransfer/messagingTransferFlows/remoteMessagingTransferFlow"),
		// 					Status: to.Ptr(armdatatransfer.CommonTransferFlowStatusEnabled),
		// 					FlowProfileName: to.Ptr("flowProfileName"),
		// 					ProvisioningState: to.Ptr(armdatatransfer.ProvisioningStateSucceeded),
		// 					MessagingDataResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/testRG/providers/Microsoft.ServiceBus/namespaces/testnamespace/queues/testqueue"),
		// 					MessagingOptions: &armdatatransfer.MessagingOptions{
		// 						BillingTier: to.Ptr(armdatatransfer.FlowBillingTierStandard),
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
