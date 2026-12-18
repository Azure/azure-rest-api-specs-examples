package armquota_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/quota/armquota/v2"
)

// Generated from example definition: 2026-09-01-preview/IncomingQuotaTransfers/IncomingQuotaTransfers_Reject.json
func ExampleIncomingQuotaTransfersClient_Reject() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armquota.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewIncomingQuotaTransfersClient("aaaaaaaa-bbbb-cccc-dddd-000000000002").Reject(ctx, "Microsoft.Compute", "eastus", "12345678-1234-1234-1234-1234567890ab", "abc123", &armquota.IncomingQuotaTransfersClientRejectOptions{
		Body: &armquota.IncomingQuotaTransferRejectRequest{
			Reason: to.Ptr("Recipient capacity already satisfied."),
		}})
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armquota.IncomingQuotaTransfersClientRejectResponse{
	// 	IncomingQuotaTransfer: armquota.IncomingQuotaTransfer{
	// 		ID: to.Ptr("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-000000000002/providers/Microsoft.Compute/locations/eastus/providers/Microsoft.Quota/incomingQuotaTransfers/12345678-1234-1234-1234-1234567890ab"),
	// 		Name: to.Ptr("12345678-1234-1234-1234-1234567890ab"),
	// 		Type: to.Ptr("Microsoft.Quota/incomingQuotaTransfers"),
	// 		Etag: to.Ptr("r-abc3"),
	// 		Properties: &armquota.IncomingQuotaTransferProperties{
	// 			ProvisioningState: to.Ptr(armquota.TransferProvisioningStateSucceeded),
	// 			TransferStatus: to.Ptr(armquota.TransferStatusRejected),
	// 			TransferID: to.Ptr("12345678-1234-1234-1234-1234567890ab"),
	// 			TransferRef: to.Ptr("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-000000000001/providers/Microsoft.Compute/locations/eastus/providers/Microsoft.Quota/quotaTransfers/compute-stdDv5-uplift-101"),
	// 			SourceSubscriptionID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000001"),
	// 			SourceTenantID: to.Ptr("aaaaaaaa-bbbb-cccc-dddd-000000000098"),
	// 			BillingAccountID: to.Ptr("1234567890"),
	// 			ResourceName: to.Ptr("standardDv5Family"),
	// 			Amount: to.Ptr[int64](50),
	// 			SourceEtag: to.Ptr("abc125"),
	// 			Rejection: &armquota.RejectionRecord{
	// 				Reason: to.Ptr("Recipient capacity already satisfied."),
	// 				Actor: to.Ptr("recipient-admin@contoso.com"),
	// 				OccurredAt: to.Ptr(time.Date(2026, time.November, 10, 20, 10, 2, 0, time.UTC)),
	// 			},
	// 		},
	// 	},
	// }
}
