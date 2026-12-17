package armworkloadorchestration_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/workloadorchestration/armworkloadorchestration"
)

// Generated from example definition: 2026-05-01-preview/SolutionDeployments_CreateOrUpdate_MaximumSet_Gen.json
func ExampleSolutionDeploymentsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armworkloadorchestration.NewClientFactory("45FB0C97-8A30-4DA8-81E4-5DFCBED80DBA", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewSolutionDeploymentsClient().BeginCreateOrUpdate(ctx, "rgconfigurationmanager", "nhlqmzheqzagkdztldtqj", armworkloadorchestration.SolutionDeployment{
		Properties: &armworkloadorchestration.SolutionDeploymentProperties{
			SolutionTemplateProperties: &armworkloadorchestration.SolutionTemplateMetadata{
				SubscriptionID:    to.Ptr("drkshbgxfn"),
				ResourceGroupName: to.Ptr("buqhpshsfrejqxsuurhwaim"),
				Name:              to.Ptr("tbldbhhnetgrzp"),
				Version:           to.Ptr("bamks"),
			},
			Input: map[string]any{},
			TargetProperties: &armworkloadorchestration.TargetMetadata{
				Capabilities: []*string{
					to.Ptr("ruaslqqdcjxbajpkutaxlkhifw"),
				},
				TargetIDs: []*string{},
			},
		},
		Tags: map[string]*string{
			"key3698": to.Ptr("udidcwksblfqmkdumfx"),
		},
		Location: to.Ptr("igudkwioxbauvezpqnxfpzihalxw"),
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
	// res = armworkloadorchestration.SolutionDeploymentsClientCreateOrUpdateResponse{
	// 	SolutionDeployment: armworkloadorchestration.SolutionDeployment{
	// 		Properties: &armworkloadorchestration.SolutionDeploymentProperties{
	// 			SolutionTemplateProperties: &armworkloadorchestration.SolutionTemplateMetadata{
	// 				SubscriptionID: to.Ptr("drkshbgxfn"),
	// 				ResourceGroupName: to.Ptr("buqhpshsfrejqxsuurhwaim"),
	// 				Name: to.Ptr("tbldbhhnetgrzp"),
	// 				Version: to.Ptr("bamks"),
	// 			},
	// 			Input: map[string]any{
	// 			},
	// 			Output: map[string]any{
	// 			},
	// 			TargetProperties: &armworkloadorchestration.TargetMetadata{
	// 				Capabilities: []*string{
	// 					to.Ptr("ruaslqqdcjxbajpkutaxlkhifw"),
	// 				},
	// 				TargetIDs: []*string{
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armworkloadorchestration.ProvisioningStateSucceeded),
	// 		},
	// 		ETag: to.Ptr("edcx"),
	// 		Tags: map[string]*string{
	// 			"key3698": to.Ptr("udidcwksblfqmkdumfx"),
	// 		},
	// 		Location: to.Ptr("igudkwioxbauvezpqnxfpzihalxw"),
	// 		ID: to.Ptr("/subscriptions/329B3ADC-9319-4E19-9CF0-58102804FD70/resourceGroups/myResourceGroupName/providers/Microsoft.Edge/solutionDeployments/nhlqmzheqzagkdztldtqj"),
	// 		Name: to.Ptr("nhlqmzheqzagkdztldtqj"),
	// 		Type: to.Ptr("dalghsrbwuslwucrwxowctltuzwofp"),
	// 		SystemData: &armworkloadorchestration.SystemData{
	// 			CreatedBy: to.Ptr("hjletbqftaldunslzneyk"),
	// 			CreatedByType: to.Ptr(armworkloadorchestration.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2026, time.May, 12, 7, 37, 20, 943000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("qqvqoifahwfpbhizbaskazu"),
	// 			LastModifiedByType: to.Ptr(armworkloadorchestration.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2026, time.May, 12, 7, 37, 20, 943000000, time.UTC)),
	// 		},
	// 	},
	// }
}
