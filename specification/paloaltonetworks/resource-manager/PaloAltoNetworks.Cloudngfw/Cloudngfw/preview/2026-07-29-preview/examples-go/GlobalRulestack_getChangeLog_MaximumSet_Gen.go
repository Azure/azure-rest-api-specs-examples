package armpanngfw_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/paloaltonetworksngfw/armpanngfw/v2"
)

// Generated from example definition: 2026-07-29-preview/GlobalRulestack_getChangeLog_MaximumSet_Gen.json
func ExampleGlobalRulestackClient_GetChangeLog_globalRulestackGetChangeLogMaximumSetGen() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armpanngfw.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewGlobalRulestackClient().GetChangeLog(ctx, "praval", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armpanngfw.GlobalRulestackClientGetChangeLogResponse{
	// 	Changelog: armpanngfw.Changelog{
	// 		Changes: []*string{
	// 			to.Ptr("aaaa"),
	// 		},
	// 		LastCommitted: to.Ptr(time.Date(2022, time.September, 9, 5, 8, 24, 229000000, time.UTC)),
	// 		LastModified: to.Ptr(time.Date(2022, time.September, 9, 5, 8, 24, 229000000, time.UTC)),
	// 	},
	// }
}
