package armoperationalinsights_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/operationalinsights/armoperationalinsights/v3"
)

// Generated from example definition: 2026-03-01/QueryPackQueriesGet.json
func ExampleQueriesClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armoperationalinsights.NewClientFactory("86dc51d3-92ed-4d7e-947a-775ea79b4918", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewQueriesClient().Get(ctx, "my-resource-group", "my-querypack", "a449f8af-8e64-4b3a-9b16-5a7165ff98c4", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armoperationalinsights.QueriesClientGetResponse{
	// 	LogAnalyticsQueryPackQuery: armoperationalinsights.LogAnalyticsQueryPackQuery{
	// 		Name: to.Ptr("a449f8af-8e64-4b3a-9b16-5a7165ff98c4"),
	// 		Type: to.Ptr("microsoft.operationalinsights/queryPacks/queries"),
	// 		ID: to.Ptr("/subscriptions/86dc51d3-92ed-4d7e-947a-775ea79b4918/resourceGroups/my-resource-group/providers/microsoft.operationalinsights/queryPacks/my-querypack/queries/a449f8af-8e64-4b3a-9b16-5a7165ff98c4"),
	// 		Properties: &armoperationalinsights.LogAnalyticsQueryPackQueryProperties{
	// 			Description: to.Ptr("Thie query fetcges the recent exceptions from the last 24 hours"),
	// 			Body: to.Ptr("let newExceptionsTimeRange = 1d;\nlet timeRangeToCheckBefore = 7d;\nexceptions\n| where timestamp < ago(timeRangeToCheckBefore)\n| summarize count() by problemId\n| join kind= rightanti (\nexceptions\n| where timestamp >= ago(newExceptionsTimeRange)\n| extend stack = tostring(details[0].rawStack)\n| summarize count(), dcount(user_AuthenticatedId), min(timestamp), max(timestamp), any(stack) by problemId  \n) on problemId \n| order by  count_ desc\n"),
	// 			DisplayName: to.Ptr("Exceptions - New in the last 24 hours"),
	// 			ID: to.Ptr("a449f8af-8e64-4b3a-9b16-5a7165ff98c4"),
	// 			TimeCreated: to.Ptr(time.Date(2018, time.February, 12, 11, 44, 39, 298063400, time.UTC)),
	// 			TimeModified: to.Ptr(time.Date(2018, time.February, 14, 13, 13, 19, 338139400, time.UTC)),
	// 		},
	// 		SystemData: &armoperationalinsights.SystemData{
	// 			CreatedAt: to.Ptr(time.Date(2020, time.February, 3, 1, 1, 1, 107505600, time.UTC)),
	// 			CreatedBy: to.Ptr("string"),
	// 			CreatedByType: to.Ptr(armoperationalinsights.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2020, time.February, 4, 2, 3, 1, 197434600, time.UTC)),
	// 			LastModifiedBy: to.Ptr("string"),
	// 			LastModifiedByType: to.Ptr(armoperationalinsights.CreatedByTypeApplication),
	// 		},
	// 	},
	// }
}
