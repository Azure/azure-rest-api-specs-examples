package armmarketplaceprofessionalservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplaceprofessionalservice"
)

// Generated from example definition: 2026-05-01/ProfessionalServiceUnsubscribe.json
func ExampleProfessionalServiceSubscriptionLevelClient_BeginUnsubscribe() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplaceprofessionalservice.NewClientFactory("1a950b42-75c2-44a6-ab02-fc0f840997aa", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewProfessionalServiceSubscriptionLevelClient().BeginUnsubscribe(ctx, "myResourceGroup", "myPsResource", armmarketplaceprofessionalservice.UnsubscribeOptions{
		UnsubscribeOnly: to.Ptr(true),
		ReasonCode:      to.Ptr[int32](4),
		Feedback:        to.Ptr("Engagement complete"),
		DeletionSource:  to.Ptr(armmarketplaceprofessionalservice.DeletionSourceCustomerCancellation),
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
	// res = armmarketplaceprofessionalservice.ProfessionalServiceSubscriptionLevelClientUnsubscribeResponse{
	// 	ProfessionalServiceResource: armmarketplaceprofessionalservice.ProfessionalServiceResource{
	// 		ID: to.Ptr("/subscriptions/1a950b42-75c2-44a6-ab02-fc0f840997aa/resourceGroups/myResourceGroup/providers/Microsoft.ProfessionalService/resources/myPsResource"),
	// 		Name: to.Ptr("myPsResource"),
	// 		Type: to.Ptr("Microsoft.ProfessionalService/resources"),
	// 		Location: to.Ptr("global"),
	// 		Tags: map[string]*string{
	// 		},
	// 		SystemData: &armmarketplaceprofessionalservice.SystemData{
	// 			CreatedBy: to.Ptr("user@contoso.com"),
	// 			CreatedByType: to.Ptr(armmarketplaceprofessionalservice.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.April, 1, 10, 30, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armmarketplaceprofessionalservice.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.April, 1, 10, 30, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armmarketplaceprofessionalservice.ProfessionalServiceResourceProperties{
	// 			ProvisioningState: to.Ptr(armmarketplaceprofessionalservice.ProfessionalServiceProvisioningStateSucceeded),
	// 			AssetID: to.Ptr("e24b5b6b-2dfc-41ea-c457-46d0c42494af"),
	// 			Description: to.Ptr("Contoso consulting engagement"),
	// 			Status: to.Ptr(armmarketplaceprofessionalservice.ProfessionalServiceResourceStatusUnsubscribed),
	// 			StatusReason: to.Ptr(armmarketplaceprofessionalservice.SubscriptionStatusReasonNone),
	// 			Quantity: to.Ptr[int64](1),
	// 			PublisherName: to.Ptr("Contoso"),
	// 			PlanName: to.Ptr("Professional Service Plan"),
	// 			OfferName: to.Ptr("Contoso Consulting Offer"),
	// 			TermUnit: to.Ptr("P1M"),
	// 			BillingPeriod: to.Ptr("P1M"),
	// 			TermStartDate: to.Ptr(time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)),
	// 			TermEndDate: to.Ptr(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)),
	// 			AutoRenew: to.Ptr(false),
	// 			IsFreeTrial: to.Ptr(false),
	// 			Storefront: to.Ptr("AzurePortal"),
	// 			QuoteID: to.Ptr("11d0b05ae5a5"),
	// 			ProductCode: to.Ptr("0009ffc0-0000-0160-886c-6ed856eaff86"),
	// 		},
	// 	},
	// }
}
