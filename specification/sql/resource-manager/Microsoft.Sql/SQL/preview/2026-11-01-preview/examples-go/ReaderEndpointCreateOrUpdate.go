package armsql_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/sql/armsql/v2"
)

// Generated from example definition: 2026-11-01-preview/ReaderEndpointCreateOrUpdate.json
func ExampleReaderEndpointsClient_BeginCreateOrUpdate_createOrUpdateAReaderEndpointWithAllProperties() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armsql.NewClientFactory("00000000-1111-2222-3333-444444444444", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewReaderEndpointsClient().BeginCreateOrUpdate(ctx, "Default", "reader-endpoint-server", "reader-endpoint-test-1", armsql.ReaderEndpoint{
		Properties: &armsql.ReaderEndpointProperties{
			ReaderEndpointPrimaryInfo: &armsql.ReaderEndpointPrimaryInfo{
				PrimaryDatabaseID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/primary-server/databases/primary-database"),
				PrimaryServerID:   to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/primary-server"),
			},
			Databases: []*string{
				to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/databases/testdb"),
				to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/databases/testdb2"),
			},
		},
		Tags: map[string]*string{
			"tagKey1": to.Ptr("TagValue1"),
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
	// res = armsql.ReaderEndpointsClientCreateOrUpdateResponse{
	// 	ReaderEndpoint: armsql.ReaderEndpoint{
	// 		ID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/readerEndpoints/reader-endpoint-test-1"),
	// 		Name: to.Ptr("reader-endpoint-test-1"),
	// 		Type: to.Ptr("Microsoft.Sql/servers/readerEndpoints"),
	// 		Location: to.Ptr("East US"),
	// 		Tags: map[string]*string{
	// 			"tagKey1": to.Ptr("TagValue1"),
	// 		},
	// 		Properties: &armsql.ReaderEndpointProperties{
	// 			ReaderEndpointPrimaryInfo: &armsql.ReaderEndpointPrimaryInfo{
	// 				PrimaryDatabaseID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/primary-server/databases/primary-database"),
	// 				PrimaryServerID: to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/primary-server"),
	// 			},
	// 			Databases: []*string{
	// 				to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/databases/testdb"),
	// 				to.Ptr("/subscriptions/00000000-1111-2222-3333-444444444444/resourceGroups/Default/providers/Microsoft.Sql/servers/reader-endpoint-server/databases/testdb2"),
	// 			},
	// 			ProvisioningState: to.Ptr(armsql.ReaderEndpointProvisioningStateInProgress),
	// 		},
	// 	},
	// }
}
