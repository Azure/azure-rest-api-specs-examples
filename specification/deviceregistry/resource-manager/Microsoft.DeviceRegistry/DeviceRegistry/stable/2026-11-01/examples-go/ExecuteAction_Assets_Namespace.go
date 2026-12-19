package armdeviceregistry_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/deviceregistry/armdeviceregistry/v3"
)

// Generated from example definition: 2026-11-01/ExecuteAction_Assets_Namespace.json
func ExampleNamespaceAssetsClient_BeginExecuteAction() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armdeviceregistry.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNamespaceAssetsClient().BeginExecuteAction(ctx, "myResourceGroup", "my-namespace-1", "my-asset-1", armdeviceregistry.NamespaceAssetExecuteActionRequest{
		ManagementActionName: to.Ptr("my-asset-action-1"),
		ManagementGroupName:  to.Ptr("my-asset-group-1"),
		Payload: map[string]any{
			"prop1": "value1",
			"prop2": "123",
			"prop3": true,
			"prop4": map[string]any{
				"subProp1": "subValue1",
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
	// res = armdeviceregistry.NamespaceAssetsClientExecuteActionResponse{
	// }
}
