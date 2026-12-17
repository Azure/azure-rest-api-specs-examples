package armconfluent_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/confluent/armconfluent/v2"
)

// Generated from example definition: 2026-10-21-preview/MonitorTagRules_CreateOrUpdate_MinimumSet_Gen.json
func ExampleMonitorTagRulesClient_CreateOrUpdate_monitorTagRulesCreateOrUpdateMinimumSet() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armconfluent.NewClientFactory("DC34558A-05D3-4370-AED8-75E60B381F94", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewMonitorTagRulesClient().CreateOrUpdate(ctx, "rgconfluent", "myOrganization", "productionLogs", "logRules", armconfluent.MonitorTagRule{
		Properties: &armconfluent.MonitorTagRuleProperties{},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armconfluent.MonitorTagRulesClientCreateOrUpdateResponse{
	// 	MonitorTagRule: armconfluent.MonitorTagRule{
	// 		ID: to.Ptr("/subscriptions/DC34558A-05D3-4370-AED8-75E60B381F94/resourceGroups/rgconfluent/providers/Microsoft.Confluent/organizations/myOrganization/monitors/productionLogs/tagRules/logRules"),
	// 		Name: to.Ptr("logRules"),
	// 		Type: to.Ptr("Microsoft.Confluent/organizations/monitors/tagRules"),
	// 		Properties: &armconfluent.MonitorTagRuleProperties{
	// 			ProvisioningState: to.Ptr(armconfluent.ProvisionStateSucceeded),
	// 		},
	// 	},
	// }
}
