package armfrontdoor_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/frontdoor/armfrontdoor/v2"
)

// Generated from example definition: 2026-04-01/NetworkExperimentGetLatencyScorecard.json
func ExampleReportsClient_GetLatencyScorecards() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armfrontdoor.NewClientFactory("subid", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewReportsClient().GetLatencyScorecards(ctx, "MyResourceGroup", "MyProfile", "MyExperiment", armfrontdoor.LatencyScorecardAggregationIntervalDaily, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armfrontdoor.ReportsClientGetLatencyScorecardsResponse{
	// 	LatencyScorecard: armfrontdoor.LatencyScorecard{
	// 		Name: to.Ptr("DailyLatencyScorecard"),
	// 		ID: to.Ptr("/subscriptions/subid/resourceGroups/MyResourceGroup/providers/Microsoft.Network/NetworkExperimentProfiles/MyProfile/Experiments/MyExperiment/LatencyScorecard"),
	// 		Properties: &armfrontdoor.LatencyScorecardProperties{
	// 			Description: to.Ptr("This scorecard is the latency scorecard, aggregated over a day"),
	// 			Country: to.Ptr("USA"),
	// 			EndDateTimeUTC: to.Ptr(time.Date(2019, time.September, 21, 17, 32, 28, 0, time.UTC)),
	// 			EndpointA: to.Ptr("https://endpointA.com"),
	// 			EndpointB: to.Ptr("https://endpoingB.com"),
	// 			StartDateTimeUTC: to.Ptr(time.Date(2019, time.July, 21, 17, 32, 28, 0, time.UTC)),
	// 		},
	// 	},
	// }
}
