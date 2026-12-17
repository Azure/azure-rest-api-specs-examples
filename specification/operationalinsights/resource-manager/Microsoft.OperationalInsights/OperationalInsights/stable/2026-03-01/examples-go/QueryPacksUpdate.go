package armoperationalinsights_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/operationalinsights/armoperationalinsights/v3"
)

// Generated from example definition: 2026-03-01/QueryPacksUpdate.json
func ExampleQueryPacksClient_CreateOrUpdate_queryPackUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armoperationalinsights.NewClientFactory("86dc51d3-92ed-4d7e-947a-775ea79b4919", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewQueryPacksClient().CreateOrUpdate(ctx, "my-resource-group", "my-querypack", armoperationalinsights.LogAnalyticsQueryPack{
		Location:   to.Ptr("South Central US"),
		Properties: &armoperationalinsights.LogAnalyticsQueryPackProperties{},
		Tags: map[string]*string{
			"Tag1": to.Ptr("Value1"),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armoperationalinsights.QueryPacksClientCreateOrUpdateResponse{
	// 	LogAnalyticsQueryPack: armoperationalinsights.LogAnalyticsQueryPack{
	// 		Name: to.Ptr("my-querypack"),
	// 		Type: to.Ptr("microsoft.operationalinsights/querypacks"),
	// 		ID: to.Ptr("/subscriptions/86dc51d3-92ed-4d7e-947a-775ea79b4919/resourceGroups/my-resource-group/providers/microsoft.operationalinsights/queryPacks/my-querypack"),
	// 		Location: to.Ptr("South Central US"),
	// 		Properties: &armoperationalinsights.LogAnalyticsQueryPackProperties{
	// 			ProvisioningState: to.Ptr("Succeeded"),
	// 			QueryPackID: to.Ptr("aac8fc00-2b68-441e-8f9b-ded8748dc635"),
	// 			TimeCreated: to.Ptr(time.Date(2019, time.June, 4, 12, 37, 56, 854365200, time.UTC)),
	// 			TimeModified: to.Ptr(time.Date(2019, time.August, 4, 12, 37, 56, 854365200, time.UTC)),
	// 		},
	// 		Tags: map[string]*string{
	// 			"Tag1": to.Ptr("Value1"),
	// 		},
	// 	},
	// }
}
