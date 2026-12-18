package armquota_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/quota/armquota/v2"
)

// Generated from example definition: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_List.json
func ExampleTransfersClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armquota.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewTransfersClient("aaaaaaaa-bbbb-cccc-dddd-000000000001").NewListPager("Microsoft.Compute", "eastus", nil)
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
		// page = armquota.TransfersClientListResponse{
		// 	TransferListResult: armquota.TransferListResult{
		// 		Value: []*armquota.Transfer{
		// 			{
		// 				ID: to.Ptr("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-000000000001/providers/Microsoft.Compute/locations/eastus/providers/Microsoft.Quota/quotaTransfers/compute-stdDv5-uplift-101"),
		// 				Name: to.Ptr("compute-stdDv5-uplift-101"),
		// 				Type: to.Ptr("Microsoft.Quota/quotaTransfers"),
		// 				Etag: to.Ptr("abc123"),
		// 				Properties: &armquota.TransferProperties{
		// 					ProvisioningState: to.Ptr(armquota.TransferProvisioningStateSucceeded),
		// 					TransferStatus: to.Ptr(armquota.TransferStatusPending),
		// 					TransferID: to.Ptr("12345678-1234-1234-1234-1234567890ab"),
		// 					DisplayName: to.Ptr("Move 50 Dv5 vCPU to recipient"),
		// 					DestinationSubscriptionID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000002"),
		// 					DestinationTenantID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000099"),
		// 					BillingAccountID: to.Ptr("1234567890"),
		// 					ResourceName: to.Ptr("standardDv5Family"),
		// 					Amount: to.Ptr[int64](50),
		// 					AutoApprove: to.Ptr(false),
		// 					CreatedAt: to.Ptr(time.Date(2026, time.November, 10, 17, 0, 0, 0, time.UTC)),
		// 					ExpiresAt: to.Ptr(time.Date(2026, time.November, 17, 17, 0, 0, 0, time.UTC)),
		// 					CreatedBy: to.Ptr("donor-admin@contoso.com"),
		// 				},
		// 			},
		// 			{
		// 				ID: to.Ptr("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-000000000001/providers/Microsoft.Compute/locations/eastus/providers/Microsoft.Quota/quotaTransfers/compute-stdDv5-autoapprove-202"),
		// 				Name: to.Ptr("compute-stdDv5-autoapprove-202"),
		// 				Type: to.Ptr("Microsoft.Quota/quotaTransfers"),
		// 				Etag: to.Ptr("def456"),
		// 				Properties: &armquota.TransferProperties{
		// 					ProvisioningState: to.Ptr(armquota.TransferProvisioningStateSucceeded),
		// 					TransferStatus: to.Ptr(armquota.TransferStatusCompleted),
		// 					TransferID: to.Ptr("abcdef12-3456-7890-abcd-ef1234567890"),
		// 					DisplayName: to.Ptr("Move 25 Dv5 vCPU - auto approved"),
		// 					DestinationSubscriptionID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000002"),
		// 					DestinationTenantID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000099"),
		// 					BillingAccountID: to.Ptr("1234567890"),
		// 					ResourceName: to.Ptr("standardDv5Family"),
		// 					Amount: to.Ptr[int64](25),
		// 					AutoApprove: to.Ptr(true),
		// 					CreatedAt: to.Ptr(time.Date(2026, time.November, 10, 18, 5, 0, 0, time.UTC)),
		// 					CreatedBy: to.Ptr("donor-admin@contoso.com"),
		// 					Approval: &armquota.ApprovalRecord{
		// 						Actor: to.Ptr("donor-admin@contoso.com"),
		// 						OccurredAt: to.Ptr(time.Date(2026, time.November, 10, 18, 5, 2, 0, time.UTC)),
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
