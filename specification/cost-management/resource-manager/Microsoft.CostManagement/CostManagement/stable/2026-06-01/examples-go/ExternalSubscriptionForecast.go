package armcostmanagement_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/costmanagement/armcostmanagement/v3"
)

// Generated from example definition: 2026-06-01/ExternalSubscriptionForecast.json
func ExampleForecastClient_ExternalCloudProviderUsage_externalSubscriptionForecast() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcostmanagement.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewForecastClient().ExternalCloudProviderUsage(ctx, armcostmanagement.ExternalCloudProviderTypeExternalSubscriptions, "100", armcostmanagement.ForecastDefinition{
		Type: to.Ptr(armcostmanagement.ForecastTypeUsage),
		Dataset: &armcostmanagement.ForecastDataset{
			Aggregation: map[string]*armcostmanagement.ForecastAggregation{
				"totalCost": {
					Name:     to.Ptr(armcostmanagement.FunctionNameCost),
					Function: to.Ptr(armcostmanagement.FunctionTypeSum),
				},
			},
			Filter: &armcostmanagement.ForecastFilter{
				And: []*armcostmanagement.ForecastFilter{
					{
						Or: []*armcostmanagement.ForecastFilter{
							{
								Dimensions: &armcostmanagement.ForecastComparisonExpression{
									Name:     to.Ptr("ResourceLocation"),
									Operator: to.Ptr(armcostmanagement.ForecastOperatorTypeIn),
									Values: []*string{
										to.Ptr("East US"),
										to.Ptr("West Europe"),
									},
								},
							},
							{
								Tags: &armcostmanagement.ForecastComparisonExpression{
									Name:     to.Ptr("Environment"),
									Operator: to.Ptr(armcostmanagement.ForecastOperatorTypeIn),
									Values: []*string{
										to.Ptr("UAT"),
										to.Ptr("Prod"),
									},
								},
							},
						},
					},
					{
						Dimensions: &armcostmanagement.ForecastComparisonExpression{
							Name:     to.Ptr("ResourceGroup"),
							Operator: to.Ptr(armcostmanagement.ForecastOperatorTypeIn),
							Values: []*string{
								to.Ptr("API"),
							},
						},
					},
				},
			},
			Granularity: to.Ptr(armcostmanagement.GranularityTypeDaily),
		},
		TimePeriod: &armcostmanagement.ForecastTimePeriod{
			From: to.Ptr(time.Date(2022, time.August, 1, 0, 0, 0, 0, time.UTC)),
			To:   to.Ptr(time.Date(2022, time.August, 31, 23, 59, 59, 0, time.UTC)),
		},
		Timeframe: to.Ptr(armcostmanagement.ForecastTimeframeCustom),
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armcostmanagement.ForecastClientExternalCloudProviderUsageResponse{
	// 	ForecastResult: armcostmanagement.ForecastResult{
	// 		Name: to.Ptr("d99477af-7510-40ee-aca2-e59bdca0d10d"),
	// 		Type: to.Ptr("Microsoft.CostManagement/query"),
	// 		ID: to.Ptr("/providers/Microsoft.CostManagement/externalSubscriptions/100/query/d99477af-7510-40ee-aca2-e59bdca0d10d"),
	// 		Properties: &armcostmanagement.ForecastProperties{
	// 			Columns: []*armcostmanagement.ForecastColumn{
	// 				{
	// 					Name: to.Ptr("PreTaxCost"),
	// 					Type: to.Ptr("Number"),
	// 				},
	// 				{
	// 					Name: to.Ptr("UsageDate"),
	// 					Type: to.Ptr("Number"),
	// 				},
	// 				{
	// 					Name: to.Ptr("CostStatus"),
	// 					Type: to.Ptr("String"),
	// 				},
	// 				{
	// 					Name: to.Ptr("Currency"),
	// 					Type: to.Ptr("String"),
	// 				},
	// 			},
	// 			Rows: [][]any{
	// 			},
	// 		},
	// 	},
	// }
}
