package armresourcehealth_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resourcehealth/armresourcehealth"
)

// Generated from example definition: 2026-07-01/Event_fetchBillingCommunicationDetailsBySubscriptionIdAndTrackingId.json
func ExampleEventClient_FetchBilllingCommunicationDetailsBySubscriptionIDAndTrackingID() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresourcehealth.NewClientFactory("subscriptionId", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewEventClient().FetchBilllingCommunicationDetailsBySubscriptionIDAndTrackingID(ctx, "eventTrackingId", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armresourcehealth.EventClientFetchBilllingCommunicationDetailsBySubscriptionIDAndTrackingIDResponse{
	// 	Event: armresourcehealth.Event{
	// 		Name: to.Ptr("{eventTrackingId}"),
	// 		Type: to.Ptr("/providers/Microsoft.ResourceHealth/events"),
	// 		ID: to.Ptr("/providers/Microsoft.ResourceHealth/events/{eventTrackingId}"),
	// 		Properties: &armresourcehealth.EventProperties{
	// 			Article: &armresourcehealth.EventPropertiesArticle{
	// 				ArticleContent: to.Ptr("<html>Upcoming billing changes to your resources</html>"),
	// 			},
	// 			BillingID: to.Ptr("595959"),
	// 			CurrencyType: to.Ptr("USD"),
	// 			EnableChatWithUs: to.Ptr(false),
	// 			EnableMicrosoftSupport: to.Ptr(true),
	// 			EventLevel: to.Ptr(armresourcehealth.EventLevelValuesWarning),
	// 			EventSource: to.Ptr(armresourcehealth.EventSourceValuesServiceHealth),
	// 			EventSubType: to.Ptr(armresourcehealth.EventSubTypeValuesUnderbilling),
	// 			EventType: to.Ptr(armresourcehealth.EventTypeValuesBilling),
	// 			Faqs: []*armresourcehealth.Faq{
	// 				{
	// 					Answer: to.Ptr("This is an answer"),
	// 					LocaleCode: to.Ptr("en"),
	// 					Question: to.Ptr("This is a question"),
	// 				},
	// 			},
	// 			Header: to.Ptr("Your service might have been impacted by an Azure service issue"),
	// 			HirStage: to.Ptr("resolved"),
	// 			Impact: []*armresourcehealth.Impact{
	// 				{
	// 					ImpactedRegions: []*armresourcehealth.ImpactedServiceRegion{
	// 						{
	// 							ImpactedRegion: to.Ptr("Global"),
	// 							ImpactedSubscriptions: []*string{
	// 								to.Ptr("{subscriptionId}"),
	// 							},
	// 							ImpactedTenants: []*string{
	// 							},
	// 							LastUpdateTime: to.Ptr(time.Date(2025, time.May, 13, 15, 43, 48, 120353000, time.UTC)),
	// 							Status: to.Ptr(armresourcehealth.EventStatusValuesActive),
	// 							Updates: []*armresourcehealth.Update{
	// 								{
	// 									Summary: to.Ptr("Upcoming billing changes to your resources."),
	// 									UpdateDateTime: to.Ptr(time.Date(2025, time.May, 13, 15, 43, 48, 120353000, time.UTC)),
	// 								},
	// 							},
	// 						},
	// 					},
	// 					ImpactedService: to.Ptr("Microsoft Cost Management"),
	// 					ImpactedServiceGUID: to.Ptr("80853877-1df8-40c2-9c79-44c0d1c95e01"),
	// 				},
	// 			},
	// 			ImpactMitigationTime: to.Ptr(time.Date(2025, time.July, 14, 15, 43, 48, 120353000, time.UTC)),
	// 			ImpactStartTime: to.Ptr(time.Date(2025, time.June, 12, 14, 45, 48, 120353000, time.UTC)),
	// 			IsEventSensitive: to.Ptr(false),
	// 			IsHIR: to.Ptr(false),
	// 			LastUpdateTime: to.Ptr(time.Date(2025, time.May, 13, 15, 43, 48, 120353000, time.UTC)),
	// 			Level: to.Ptr(armresourcehealth.LevelValuesWarning),
	// 			Links: []*armresourcehealth.Link{
	// 				{
	// 					Type: to.Ptr(armresourcehealth.LinkTypeValuesHyperlink),
	// 					BladeName: to.Ptr("RequestRCABlade"),
	// 					DisplayText: &armresourcehealth.LinkDisplayText{
	// 						LocalizedValue: to.Ptr("Request RCA"),
	// 						Value: to.Ptr("Request RCA"),
	// 					},
	// 					ExtensionName: to.Ptr("Microsoft_Azure_Health"),
	// 					Parameters: map[string]any{
	// 						"rcaRequested": "False",
	// 						"trackingId": "{eventTrackingId}",
	// 					},
	// 				},
	// 				{
	// 					Type: to.Ptr(armresourcehealth.LinkTypeValuesButton),
	// 					BladeName: to.Ptr("AzureHealthBrowseBlade"),
	// 					DisplayText: &armresourcehealth.LinkDisplayText{
	// 						LocalizedValue: to.Ptr("Sign up for updates"),
	// 						Value: to.Ptr("Sign up for updates"),
	// 					},
	// 					ExtensionName: to.Ptr("Microsoft_Azure_Health"),
	// 					Parameters: map[string]any{
	// 						"trackingId": "{eventTrackingId}",
	// 					},
	// 				},
	// 			},
	// 			NewRate: to.Ptr[float64](1),
	// 			OldRate: to.Ptr[float64](0.88),
	// 			Priority: to.Ptr[int32](2),
	// 			RecommendedActions: &armresourcehealth.EventPropertiesRecommendedActions{
	// 				Actions: []*armresourcehealth.EventPropertiesRecommendedActionsItem{
	// 					{
	// 						ActionText: to.Ptr("action 1"),
	// 						GroupID: to.Ptr[int32](23243),
	// 					},
	// 					{
	// 						ActionText: to.Ptr("action 2"),
	// 						GroupID: to.Ptr[int32](23432),
	// 					},
	// 				},
	// 				LocaleCode: to.Ptr("en"),
	// 				Message: to.Ptr("Recommended actions title"),
	// 			},
	// 			Status: to.Ptr(armresourcehealth.EventStatusValuesActive),
	// 			Summary: to.Ptr("Upcoming billing changes to your resources."),
	// 			Title: to.Ptr("Upcoming billing changes to your resources"),
	// 		},
	// 	},
	// }
}
