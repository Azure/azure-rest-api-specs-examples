package armmarketplacesaas_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplacesaas"
)

// Generated from example definition: 2026-04-01/SaasTenantList.json
func ExampleSaasTenantLevelClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplacesaas.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewSaasTenantLevelClient().NewListPager(nil)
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
		// page = armmarketplacesaas.SaasTenantLevelClientListResponse{
		// 	SaasTenantResourceListResult: armmarketplacesaas.SaasTenantResourceListResult{
		// 		Value: []*armmarketplacesaas.SaasTenantResource{
		// 			{
		// 				ID: to.Ptr("/providers/Microsoft.SaaS/saasresources/e24b5b6b-2dfc-41ea-c457-46d0c42494af"),
		// 				Name: to.Ptr("e24b5b6b-2dfc-41ea-c457-46d0c42494af"),
		// 				Type: to.Ptr("Microsoft.SaaS/saasresources"),
		// 				Tags: map[string]*string{
		// 				},
		// 				SystemData: &armmarketplacesaas.SystemData{
		// 					CreatedBy: to.Ptr("user@contoso.com"),
		// 					CreatedByType: to.Ptr(armmarketplacesaas.CreatedByTypeUser),
		// 					CreatedAt: to.Ptr(time.Date(2026, time.April, 1, 10, 30, 0, 0, time.UTC)),
		// 					LastModifiedBy: to.Ptr("user@contoso.com"),
		// 					LastModifiedByType: to.Ptr(armmarketplacesaas.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2026, time.April, 1, 10, 30, 0, 0, time.UTC)),
		// 				},
		// 				Properties: &armmarketplacesaas.SaasResourceProperties{
		// 					ProvisioningState: to.Ptr(armmarketplacesaas.SaasProvisioningStateSucceeded),
		// 					AssetID: to.Ptr("e24b5b6b-2dfc-41ea-c457-46d0c42494af"),
		// 					Description: to.Ptr("Contoso SaaS seat subscription"),
		// 					Status: to.Ptr(armmarketplacesaas.SaasResourceStatusSubscribed),
		// 					StatusReason: to.Ptr(armmarketplacesaas.SubscriptionStatusReasonNone),
		// 					Quantity: to.Ptr[int64](1),
		// 					PublisherName: to.Ptr("Contoso"),
		// 					PlanName: to.Ptr("SaaS Seat Plan"),
		// 					OfferName: to.Ptr("Contoso SaaS Autoactivate"),
		// 					TermUnit: to.Ptr("P1M"),
		// 					BillingPeriod: to.Ptr("P1M"),
		// 					TermStartDate: to.Ptr(time.Date(2026, time.April, 1, 0, 0, 0, 0, time.UTC)),
		// 					TermEndDate: to.Ptr(time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)),
		// 					AutoRenew: to.Ptr(true),
		// 					IsFreeTrial: to.Ptr(false),
		// 					Storefront: to.Ptr("AzurePortal"),
		// 					ProductCode: to.Ptr("0007150b-0000-0160-2654-64a36bcef7ba"),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
