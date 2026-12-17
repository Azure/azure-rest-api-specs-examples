package armconfluent_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/confluent/armconfluent/v2"
)

// Generated from example definition: 2026-10-21-preview/MonitorTagRules_ListByMonitor_MaximumSet_Gen.json
func ExampleMonitorTagRulesClient_NewListByMonitorPager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armconfluent.NewClientFactory("DC34558A-05D3-4370-AED8-75E60B381F94", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewMonitorTagRulesClient().NewListByMonitorPager("rgconfluent", "myOrganization", "productionLogs", nil)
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
		// page = armconfluent.MonitorTagRulesClientListByMonitorResponse{
		// 	MonitorTagRuleListResult: armconfluent.MonitorTagRuleListResult{
		// 		Value: []*armconfluent.MonitorTagRule{
		// 			{
		// 				ID: to.Ptr("/subscriptions/DC34558A-05D3-4370-AED8-75E60B381F94/resourceGroups/rgconfluent/providers/Microsoft.Confluent/organizations/myOrganization/monitors/productionLogs/tagRules/logRules"),
		// 				Name: to.Ptr("logRules"),
		// 				Type: to.Ptr("Microsoft.Confluent/organizations/monitors/tagRules"),
		// 				Properties: &armconfluent.MonitorTagRuleProperties{
		// 					ProvisioningState: to.Ptr(armconfluent.ProvisionStateSucceeded),
		// 					LogRules: &armconfluent.LogRules{
		// 						SendAADLogs: to.Ptr(false),
		// 						SendSubscriptionLogs: to.Ptr(false),
		// 						SendActivityLogs: to.Ptr(false),
		// 						FilteringTags: []*armconfluent.FilteringTag{
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
