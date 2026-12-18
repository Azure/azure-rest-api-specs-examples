package armcarbonoptimization_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/carbonoptimization/armcarbonoptimization"
)

// Generated from example definition: 2026-05-01-preview/queryCarbonEmissionsByBillingAccountOverallSummaryReport.json
func ExampleCarbonServiceClient_QueryCarbonEmissionReportsByBillingAccount_queryCarbonEmissionByBillingAccountOverallSummaryReport() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcarbonoptimization.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewCarbonServiceClient().QueryCarbonEmissionReportsByBillingAccount(ctx, "providers/Microsoft.Billing/billingAccounts/12345678", &armcarbonoptimization.BillingAccountOverallSummaryReportQueryFilter{
		ReportType: to.Ptr(armcarbonoptimization.ReportTypeEnumOverallSummaryReport),
		CarbonScopeList: []*armcarbonoptimization.EmissionScopeEnum{
			to.Ptr(armcarbonoptimization.EmissionScopeEnumScope1),
			to.Ptr(armcarbonoptimization.EmissionScopeEnumScope2),
			to.Ptr(armcarbonoptimization.EmissionScopeEnumScope3),
		},
		DateRange: &armcarbonoptimization.DateRange{
			Start: to.Ptr(time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)),
			End:   to.Ptr(time.Date(2024, time.June, 1, 0, 0, 0, 0, time.UTC)),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armcarbonoptimization.CarbonServiceClientQueryCarbonEmissionReportsByBillingAccountResponse{
	// 	CarbonEmissionDataListResult: armcarbonoptimization.CarbonEmissionDataListResult{
	// 		Value: []armcarbonoptimization.CarbonEmissionDataClassification{
	// 			&armcarbonoptimization.CarbonEmissionOverallSummaryData{
	// 				DataType: to.Ptr(armcarbonoptimization.ResponseDataTypeEnumOverallSummaryData),
	// 				LatestMonthEmissions: to.Ptr[float64](5.25),
	// 				PreviousMonthEmissions: to.Ptr[float64](4.8),
	// 				MonthOverMonthEmissionsChangeRatio: to.Ptr[float64](0.09375),
	// 				MonthlyEmissionsChangeValue: to.Ptr[float64](0.45),
	// 			},
	// 		},
	// 	},
	// }
}
