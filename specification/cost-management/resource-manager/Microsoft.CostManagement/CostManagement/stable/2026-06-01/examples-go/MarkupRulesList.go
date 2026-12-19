package armcostmanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/costmanagement/armcostmanagement/v3"
)

// Generated from example definition: 2026-06-01/MarkupRulesList.json
func ExampleMarkupRulesClient_NewListPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcostmanagement.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewMarkupRulesClient().NewListPager("2af90bea-080c-438c-8977-17cddd5f115a:ef5ce3cf-f5af-4fcb-a5ed-c376e1d6d2b6", "cbf78278-f4b8-43d9-8f13-47112da1c63e", nil)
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
		// page = armcostmanagement.MarkupRulesClientListResponse{
		// 	MarkupRulePagedResponse: armcostmanagement.MarkupRulePagedResponse{
		// 		Value: []*armcostmanagement.MarkupRule{
		// 			{
		// 				ID: to.Ptr("/providers/Microsoft.Billing/billingAccounts/2af90bea-080c-438c-8977-17cddd5f115a:ef5ce3cf-f5af-4fcb-a5ed-c376e1d6d2b6/billingProfiles/cbf78278-f4b8-43d9-8f13-47112da1c63e/providers/Microsoft.CostManagement/markupRules/markup-2022"),
		// 				Name: to.Ptr("markup-2022"),
		// 				Type: to.Ptr("Microsoft.CostManagement/markupRules"),
		// 				Properties: &armcostmanagement.MarkupRuleProperties{
		// 					Description: to.Ptr("Markup rule for year 2022"),
		// 					Percentage: to.Ptr[float64](5),
		// 					StartDate: to.Ptr(time.Date(2022, time.January, 1, 0, 0, 0, 0, time.UTC)),
		// 					EndDate: to.Ptr(time.Date(2022, time.December, 31, 0, 0, 0, 0, time.UTC)),
		// 					CustomerDetails: &armcostmanagement.CustomerMetadata{
		// 						BillingAccountID: to.Ptr("cff9aa6d-941c-43f2-b6cb-1d2bb34a02b4:780237f3-1aa6-4159-943b-498e0d647dd9"),
		// 						BillingProfileID: to.Ptr("08eeecee-efb2-40d5-817c-0a254d2e042c"),
		// 					},
		// 				},
		// 				SystemData: &armcostmanagement.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2020, time.June, 18, 22, 21, 51, 128714400, time.UTC)),
		// 					CreatedBy: to.Ptr("testuser"),
		// 					CreatedByType: to.Ptr(armcostmanagement.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2020, time.June, 18, 22, 21, 51, 128714400, time.UTC)),
		// 					LastModifiedBy: to.Ptr("testuser"),
		// 					LastModifiedByType: to.Ptr(armcostmanagement.CreatedByTypeUser),
		// 				},
		// 			},
		// 			{
		// 				ID: to.Ptr("/providers/Microsoft.Billing/billingAccounts/2af90bea-080c-438c-8977-17cddd5f115a:ef5ce3cf-f5af-4fcb-a5ed-c376e1d6d2b6/billingProfiles/cbf78278-f4b8-43d9-8f13-47112da1c63e/providers/Microsoft.CostManagement/markupRules/markup-2023"),
		// 				Name: to.Ptr("markup-2023"),
		// 				Type: to.Ptr("Microsoft.CostManagement/markupRules"),
		// 				Properties: &armcostmanagement.MarkupRuleProperties{
		// 					Description: to.Ptr("Markup rule for year 2023"),
		// 					Percentage: to.Ptr[float64](6),
		// 					StartDate: to.Ptr(time.Date(2023, time.January, 1, 0, 0, 0, 0, time.UTC)),
		// 					EndDate: to.Ptr(time.Date(2023, time.December, 31, 0, 0, 0, 0, time.UTC)),
		// 					CustomerDetails: &armcostmanagement.CustomerMetadata{
		// 						BillingAccountID: to.Ptr("cff9aa6d-941c-43f2-b6cb-1d2bb34a02b4:780237f3-1aa6-4159-943b-498e0d647dd9"),
		// 						BillingProfileID: to.Ptr("08eeecee-efb2-40d5-817c-0a254d2e042c"),
		// 					},
		// 				},
		// 				SystemData: &armcostmanagement.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2020, time.June, 18, 22, 21, 51, 128714400, time.UTC)),
		// 					CreatedBy: to.Ptr("testuser"),
		// 					CreatedByType: to.Ptr(armcostmanagement.CreatedByTypeUser),
		// 					LastModifiedAt: to.Ptr(time.Date(2020, time.June, 18, 22, 21, 51, 128714400, time.UTC)),
		// 					LastModifiedBy: to.Ptr("testuser"),
		// 					LastModifiedByType: to.Ptr(armcostmanagement.CreatedByTypeUser),
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
