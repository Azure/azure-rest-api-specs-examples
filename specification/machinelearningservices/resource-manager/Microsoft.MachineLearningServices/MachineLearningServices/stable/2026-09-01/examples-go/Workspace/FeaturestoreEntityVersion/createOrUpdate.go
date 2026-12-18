package armmachinelearning_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/machinelearning/armmachinelearning/v5"
)

// Generated from example definition: 2026-09-01/Workspace/FeaturestoreEntityVersion/createOrUpdate.json
func ExampleFeaturestoreEntityVersionsClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmachinelearning.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewFeaturestoreEntityVersionsClient().BeginCreateOrUpdate(ctx, "test-rg", "my-aml-workspace", "string", "string", armmachinelearning.FeaturestoreEntityVersion{
		Properties: &armmachinelearning.FeaturestoreEntityVersionProperties{
			Description: to.Ptr("string"),
			IndexColumns: []*armmachinelearning.IndexColumn{
				{
					ColumnName: to.Ptr("string"),
					DataType:   to.Ptr(armmachinelearning.FeatureDataTypeDatetime),
				},
			},
			IsAnonymous: to.Ptr(false),
			IsArchived:  to.Ptr(false),
			Properties: map[string]*string{
				"string": to.Ptr("string"),
			},
			Tags: map[string]*string{
				"string": to.Ptr("string"),
			},
		},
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
	// res = armmachinelearning.FeaturestoreEntityVersionsClientCreateOrUpdateResponse{
	// 	FeaturestoreEntityVersion: armmachinelearning.FeaturestoreEntityVersion{
	// 		Name: to.Ptr("string"),
	// 		Type: to.Ptr("string"),
	// 		ID: to.Ptr("string"),
	// 		Properties: &armmachinelearning.FeaturestoreEntityVersionProperties{
	// 			Description: to.Ptr("string"),
	// 			IndexColumns: []*armmachinelearning.IndexColumn{
	// 				{
	// 					ColumnName: to.Ptr("string"),
	// 					DataType: to.Ptr(armmachinelearning.FeatureDataTypeInteger),
	// 				},
	// 			},
	// 			IsAnonymous: to.Ptr(false),
	// 			IsArchived: to.Ptr(false),
	// 			Properties: map[string]*string{
	// 				"string": to.Ptr("string"),
	// 			},
	// 			ProvisioningState: to.Ptr(armmachinelearning.AssetProvisioningStateSucceeded),
	// 			Tags: map[string]*string{
	// 				"string": to.Ptr("string"),
	// 			},
	// 		},
	// 		SystemData: &armmachinelearning.SystemData{
	// 			CreatedAt: to.Ptr(time.Date(2020, time.January, 1, 11, 36, 56, 999000000, time.UTC)),
	// 			CreatedBy: to.Ptr("string"),
	// 			CreatedByType: to.Ptr(armmachinelearning.CreatedByTypeManagedIdentity),
	// 			LastModifiedAt: to.Ptr(time.Date(2020, time.January, 1, 11, 36, 56, 999000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("string"),
	// 			LastModifiedByType: to.Ptr(armmachinelearning.CreatedByTypeKey),
	// 		},
	// 	},
	// }
}
