package armoperationalinsights_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/operationalinsights/armoperationalinsights/v3"
)

// Generated from example definition: 2026-03-01/SummaryLogsList.json
func ExampleSummaryLogsClient_NewListByWorkspacePager() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armoperationalinsights.NewClientFactory("11111111-1111-1111-1111-111111111111", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewSummaryLogsClient().NewListByWorkspacePager("oiautorest6685", "oiautorest6685", nil)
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
		// page = armoperationalinsights.SummaryLogsClientListByWorkspaceResponse{
		// 	SummaryLogsListResult: armoperationalinsights.SummaryLogsListResult{
		// 		Value: []*armoperationalinsights.SummaryLogs{
		// 			{
		// 				Name: to.Ptr("summarylogs1"),
		// 				ID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/oiautorest6685/providers/Microsoft.OperationalInsights/workspaces/oiautorest6685/summaryLogs/summarylogs1"),
		// 				Properties: &armoperationalinsights.SummaryLogsProperties{
		// 					IsActive: to.Ptr(false),
		// 					ProvisioningState: to.Ptr(armoperationalinsights.ProvisioningStateEnumSucceeded),
		// 					RuleDefinition: &armoperationalinsights.RuleDefinition{
		// 						BinDelay: to.Ptr[int32](10),
		// 						BinSize: to.Ptr[int32](180),
		// 						BinStartTime: to.Ptr(time.Date(2020, time.February, 3, 4, 5, 6, 0, time.UTC)),
		// 						DestinationTable: to.Ptr("MyDestinationTable_CL"),
		// 						Query: to.Ptr("MyTable_CL"),
		// 					},
		// 					RuleType: to.Ptr(armoperationalinsights.RuleTypeEnumUser),
		// 					StatusCode: to.Ptr(armoperationalinsights.StatusCodeEnumUserAction),
		// 				},
		// 				SystemData: &armoperationalinsights.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2023, time.February, 3, 4, 5, 6, 0, time.UTC)),
		// 					CreatedBy: to.Ptr("22222222-2222-2222-2222-222222222222"),
		// 				},
		// 				Identity: &armoperationalinsights.SummaryLogsIdentity{
		// 					Type: to.Ptr(armoperationalinsights.SummaryLogsIdentityTypeUserAssigned),
		// 					UserAssignedIdentities: map[string]*armoperationalinsights.SummaryLogsUserIdentityProperties{
		// 						"/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/oiautorest6685/providers/Microsoft.ManagedIdentity/userAssignedIdentities/myIdentity": &armoperationalinsights.SummaryLogsUserIdentityProperties{
		// 							PrincipalID: to.Ptr("356d057d-cba5-44dd-8a30-b2e547bc416b"),
		// 							ClientID: to.Ptr("11111111-1111-1111-1111-111111111111"),
		// 						},
		// 					},
		// 				},
		// 			},
		// 			{
		// 				Name: to.Ptr("summarylogs2"),
		// 				ID: to.Ptr("/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/oiautorest6685/providers/Microsoft.OperationalInsights/workspaces/oiautorest6685/summaryLogs/summarylogs2"),
		// 				Properties: &armoperationalinsights.SummaryLogsProperties{
		// 					IsActive: to.Ptr(true),
		// 					ProvisioningState: to.Ptr(armoperationalinsights.ProvisioningStateEnumUpdating),
		// 					RuleDefinition: &armoperationalinsights.RuleDefinition{
		// 						BinDelay: to.Ptr[int32](60),
		// 						BinSize: to.Ptr[int32](720),
		// 						DestinationTable: to.Ptr("MyDestinationTable2_CL"),
		// 						Query: to.Ptr("MyTable2_CL"),
		// 					},
		// 					RuleType: to.Ptr(armoperationalinsights.RuleTypeEnumUser),
		// 				},
		// 				SystemData: &armoperationalinsights.SystemData{
		// 					CreatedAt: to.Ptr(time.Date(2023, time.April, 3, 4, 5, 6, 0, time.UTC)),
		// 					CreatedBy: to.Ptr("22222222-2222-2222-2222-222222222222"),
		// 				},
		// 				Identity: &armoperationalinsights.SummaryLogsIdentity{
		// 					PrincipalID: to.Ptr("356d057d-cba5-44dd-8a30-b2e547bc416b"),
		// 					TenantID: to.Ptr("72f988bf-86f1-41af-91ab-2d7cd011db47"),
		// 					Type: to.Ptr(armoperationalinsights.SummaryLogsIdentityTypeUserAssigned),
		// 					UserAssignedIdentities: map[string]*armoperationalinsights.SummaryLogsUserIdentityProperties{
		// 						"/subscriptions/11111111-1111-1111-1111-111111111111/resourceGroups/oiautorest6685/providers/Microsoft.ManagedIdentity/userAssignedIdentities/myIdentity": &armoperationalinsights.SummaryLogsUserIdentityProperties{
		// 							PrincipalID: to.Ptr("356d057d-cba5-44dd-8a30-b2e547bc416b"),
		// 							ClientID: to.Ptr("11111111-1111-1111-1111-111111111111"),
		// 						},
		// 					},
		// 				},
		// 			},
		// 		},
		// 	},
		// }
	}
}
