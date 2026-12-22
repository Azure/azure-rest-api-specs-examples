package armmarketplacesaas_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplacesaas"
)

// Generated from example definition: 2026-04-01/SaasPut.json
func ExampleSaasSubscriptionLevelClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplacesaas.NewClientFactory("1a950b42-75c2-44a6-ab02-fc0f840997aa", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSaasSubscriptionLevelClient().BeginCreateOrUpdate(ctx, "myResourceGroup", "mySaasResource", armmarketplacesaas.SaasResource{
		Location: to.Ptr("global"),
		Tags: map[string]*string{
			"environment": to.Ptr("test"),
		},
		Properties: &armmarketplacesaas.SaasResourceProperties{
			Description: to.Ptr("Contoso SaaS seat subscription"),
			Quantity:    to.Ptr[int64](1),
			AutoRenew:   to.Ptr(true),
			Storefront:  to.Ptr("AzurePortal"),
			QuoteID:     to.Ptr("11d0b05ae5a5"),
			ProductCode: to.Ptr("0007150b-0000-0160-2654-64a36bcef7ba"),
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
	// res = armmarketplacesaas.SaasSubscriptionLevelClientCreateOrUpdateResponse{
	// 	SaasResource: armmarketplacesaas.SaasResource{
	// 		ID: to.Ptr("/subscriptions/1a950b42-75c2-44a6-ab02-fc0f840997aa/resourceGroups/myResourceGroup/providers/Microsoft.SaaS/resources/mySaasResource"),
	// 		Name: to.Ptr("mySaasResource"),
	// 		Type: to.Ptr("Microsoft.SaaS/resources"),
	// 		Location: to.Ptr("global"),
	// 		Tags: map[string]*string{
	// 			"environment": to.Ptr("test"),
	// 		},
	// 		SystemData: &armmarketplacesaas.SystemData{
	// 			CreatedBy: to.Ptr("user@contoso.com"),
	// 			CreatedByType: to.Ptr(armmarketplacesaas.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.April, 1, 10, 30, 0, 0, time.UTC)),
	// 			LastModifiedBy: to.Ptr("user@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armmarketplacesaas.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.April, 1, 10, 30, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armmarketplacesaas.SaasResourceProperties{
	// 			ProvisioningState: to.Ptr(armmarketplacesaas.SaasProvisioningStateSucceeded),
	// 			AssetID: to.Ptr("e24b5b6b-2dfc-41ea-c457-46d0c42494af"),
	// 			Description: to.Ptr("Contoso SaaS seat subscription"),
	// 			Status: to.Ptr(armmarketplacesaas.SaasResourceStatusSubscribed),
	// 			StatusReason: to.Ptr(armmarketplacesaas.SubscriptionStatusReasonNone),
	// 			Quantity: to.Ptr[int64](1),
	// 			PublisherName: to.Ptr("Contoso"),
	// 			PlanName: to.Ptr("SaaS Seat Plan"),
	// 			OfferName: to.Ptr("Contoso SaaS Autoactivate"),
	// 			TermUnit: to.Ptr("P1M"),
	// 			BillingPeriod: to.Ptr("P1M"),
	// 			TermStartDate: to.Ptr(time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)),
	// 			TermEndDate: to.Ptr(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)),
	// 			AutoRenew: to.Ptr(true),
	// 			IsFreeTrial: to.Ptr(false),
	// 			Storefront: to.Ptr("AzurePortal"),
	// 			QuoteID: to.Ptr("11d0b05ae5a5"),
	// 			ProductCode: to.Ptr("0007150b-0000-0160-2654-64a36bcef7ba"),
	// 		},
	// 	},
	// }
}
