package armcostmanagement_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/costmanagement/armcostmanagement/v3"
)

// Generated from example definition: 2026-06-01/BenefitUtilizationSummaries/Async/GenerateBenefitUtilizationSummariesReportByBillingProfile.json
func ExampleGenerateBenefitUtilizationSummariesReportClient_BeginGenerateByBillingProfile() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armcostmanagement.NewClientFactory(cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewGenerateBenefitUtilizationSummariesReportClient().BeginGenerateByBillingProfile(ctx, "00000000-0000-0000-0000-000000000000", "CZSFR-SDFXC-DSDF", armcostmanagement.BenefitUtilizationSummariesRequest{
		EndDate:   to.Ptr(time.Date(2022, time.August, 31, 0, 0, 0, 0, time.UTC)),
		Grain:     to.Ptr(armcostmanagement.GrainDaily),
		Kind:      to.Ptr(armcostmanagement.BenefitKindReservation),
		StartDate: to.Ptr(time.Date(2022, time.June, 1, 0, 0, 0, 0, time.UTC)),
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
	// res = armcostmanagement.GenerateBenefitUtilizationSummariesReportClientGenerateByBillingProfileResponse{
	// 	BenefitUtilizationSummariesOperationStatus: armcostmanagement.BenefitUtilizationSummariesOperationStatus{
	// 		Input: &armcostmanagement.BenefitUtilizationSummariesRequest{
	// 			BillingAccountID: to.Ptr("00000000-0000-0000-0000-000000000000"),
	// 			BillingProfileID: to.Ptr("CZSFR-SDFXC-DSDF"),
	// 			EndDate: to.Ptr(time.Date(2022, time.August, 31, 0, 0, 0, 0, time.UTC)),
	// 			Grain: to.Ptr(armcostmanagement.GrainDaily),
	// 			Kind: to.Ptr(armcostmanagement.BenefitKindReservation),
	// 			StartDate: to.Ptr(time.Date(2022, time.June, 1, 0, 0, 0, 0, time.UTC)),
	// 		},
	// 		Properties: &armcostmanagement.AsyncOperationStatusProperties{
	// 			ReportURL: to.Ptr(armcostmanagement.BenefitUtilizationSummaryReportSchema("https://storage.blob.core.windows.net/details/20220611/00000000-0000-0000-0000-000000000000?sv=2016-05-31&sr=b&sig=jep8HT2aphfUkyERRZa5LRfd9RPzjXbzB%2F9TNiQ")),
	// 			SecondaryReportURL: to.Ptr(armcostmanagement.BenefitUtilizationSummaryReportSchema("https://storage-secondary.blob.core.windows.net/details/20220611/00000000-0000-0000-0000-000000000000?sv=2016-05-31&sr=b&sig=jep8HT2aphfUkyERRZa5LRfd9RPzjXbzB%2F9TNiQ")),
	// 			ValidUntil: to.Ptr(time.Date(2022, time.June, 12, 2, 56, 55, 502186900, time.UTC)),
	// 		},
	// 		Status: to.Ptr(armcostmanagement.OperationStatusType("Complete")),
	// 	},
	// }
}
