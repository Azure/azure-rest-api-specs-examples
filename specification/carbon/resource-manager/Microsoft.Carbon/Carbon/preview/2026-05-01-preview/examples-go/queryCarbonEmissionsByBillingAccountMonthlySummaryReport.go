package armcarbonoptimization_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/carbonoptimization/armcarbonoptimization"
)

// Generated from example definition: 2026-05-01-preview/queryCarbonEmissionsByBillingAccountMonthlySummaryReport.json
func ExampleCarbonServiceClient_QueryCarbonEmissionReportsByBillingAccount_queryCarbonEmissionByBillingAccountMonthlySummaryReport() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcarbonoptimization.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewCarbonServiceClient().QueryCarbonEmissionReportsByBillingAccount(ctx, "providers/Microsoft.Billing/billingAccounts/12345678", &armcarbonoptimization.BillingAccountMonthlySummaryReportQueryFilter{
		ReportType: to.Ptr(armcarbonoptimization.ReportTypeEnumMonthlySummaryReport),
		CarbonScopeList: []*armcarbonoptimization.EmissionScopeEnum{
			to.Ptr(armcarbonoptimization.EmissionScopeEnumScope1),
			to.Ptr(armcarbonoptimization.EmissionScopeEnumScope2),
			to.Ptr(armcarbonoptimization.EmissionScopeEnumScope3),
		},
		DateRange: &armcarbonoptimization.DateRange{
			Start: to.Ptr(time.Date(2024, time.March, 1, 0, 0, 0, 0, time.UTC)),
			End:   to.Ptr(time.Date(2024, time.May, 1, 0, 0, 0, 0, time.UTC)),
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
	// 			&armcarbonoptimization.CarbonEmissionMonthlySummaryData{
	// 				DataType: to.Ptr(armcarbonoptimization.ResponseDataTypeEnumMonthlySummaryData),
	// 				LatestMonthEmissions: to.Ptr[float64](5.25),
	// 				PreviousMonthEmissions: to.Ptr[float64](4.8),
	// 				MonthOverMonthEmissionsChangeRatio: to.Ptr[float64](0.09375),
	// 				MonthlyEmissionsChangeValue: to.Ptr[float64](0.45),
	// 				Date: to.Ptr("2024-05-01"),
	// 				CarbonIntensity: to.Ptr[float64](22),
	// 			},
	// 			&armcarbonoptimization.CarbonEmissionMonthlySummaryData{
	// 				DataType: to.Ptr(armcarbonoptimization.ResponseDataTypeEnumMonthlySummaryData),
	// 				LatestMonthEmissions: to.Ptr[float64](5.1),
	// 				PreviousMonthEmissions: to.Ptr[float64](4.7),
	// 				MonthOverMonthEmissionsChangeRatio: to.Ptr[float64](0.0851),
	// 				MonthlyEmissionsChangeValue: to.Ptr[float64](0.4),
	// 				Date: to.Ptr("2024-04-01"),
	// 				CarbonIntensity: to.Ptr[float64](21),
	// 			},
	// 			&armcarbonoptimization.CarbonEmissionMonthlySummaryData{
	// 				DataType: to.Ptr(armcarbonoptimization.ResponseDataTypeEnumMonthlySummaryData),
	// 				LatestMonthEmissions: to.Ptr[float64](4.95),
	// 				PreviousMonthEmissions: to.Ptr[float64](4.6),
	// 				MonthOverMonthEmissionsChangeRatio: to.Ptr[float64](0.0761),
	// 				MonthlyEmissionsChangeValue: to.Ptr[float64](0.35),
	// 				Date: to.Ptr("2024-03-01"),
	// 				CarbonIntensity: to.Ptr[float64](20),
	// 			},
	// 		},
	// 	},
	// }
}
