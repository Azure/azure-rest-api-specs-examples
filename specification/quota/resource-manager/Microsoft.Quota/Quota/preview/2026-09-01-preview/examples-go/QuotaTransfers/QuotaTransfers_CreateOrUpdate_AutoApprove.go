package armquota_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/quota/armquota/v2"
)

// Generated from example definition: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_CreateOrUpdate_AutoApprove.json
func ExampleTransfersClient_BeginCreateOrUpdate_quotaTransfersCreateOrUpdateAutoApproveSameTenant() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armquota.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewTransfersClient("aaaaaaaa-bbbb-cccc-dddd-000000000001").BeginCreateOrUpdate(ctx, "Microsoft.Compute", "eastus", "compute-stdDv5-autoapprove-202", armquota.Transfer{
		Properties: &armquota.TransferProperties{
			DisplayName:               to.Ptr("Move 25 Dv5 vCPU - auto approved"),
			DestinationSubscriptionID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000002"),
			ResourceName:              to.Ptr("standardDv5Family"),
			Amount:                    to.Ptr[int64](25),
			AutoApprove:               to.Ptr(true),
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
	// res = armquota.TransfersClientCreateOrUpdateResponse{
	// 	Transfer: armquota.Transfer{
	// 		ID: to.Ptr("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-000000000001/providers/Microsoft.Compute/locations/eastus/providers/Microsoft.Quota/quotaTransfers/compute-stdDv5-autoapprove-202"),
	// 		Name: to.Ptr("compute-stdDv5-autoapprove-202"),
	// 		Type: to.Ptr("Microsoft.Quota/quotaTransfers"),
	// 		Etag: to.Ptr("def456"),
	// 		Properties: &armquota.TransferProperties{
	// 			ProvisioningState: to.Ptr(armquota.TransferProvisioningStateSucceeded),
	// 			TransferStatus: to.Ptr(armquota.TransferStatusCompleted),
	// 			TransferID: to.Ptr("abcdef12-3456-7890-abcd-ef1234567890"),
	// 			DisplayName: to.Ptr("Move 25 Dv5 vCPU - auto approved"),
	// 			DestinationSubscriptionID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000002"),
	// 			DestinationTenantID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000099"),
	// 			BillingAccountID: to.Ptr("1234567890"),
	// 			ResourceName: to.Ptr("standardDv5Family"),
	// 			Amount: to.Ptr[int64](25),
	// 			AutoApprove: to.Ptr(true),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.November, 10, 18, 5, 0, 0, time.UTC)),
	// 			CreatedBy: to.Ptr("donor-admin@contoso.com"),
	// 			Approval: &armquota.ApprovalRecord{
	// 				Actor: to.Ptr("donor-admin@contoso.com"),
	// 				OccurredAt: to.Ptr(time.Date(2026, time.November, 10, 18, 5, 2, 0, time.UTC)),
	// 			},
	// 		},
	// 	},
	// }
}
