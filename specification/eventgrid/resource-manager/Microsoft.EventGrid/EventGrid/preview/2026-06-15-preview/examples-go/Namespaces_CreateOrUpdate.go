package armeventgrid_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/eventgrid/armeventgrid/v2"
)

// Generated from example definition: 2026-06-15-preview/Namespaces_CreateOrUpdate.json
func ExampleNamespacesClient_BeginCreateOrUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armeventgrid.NewClientFactory("8f6b6269-84f2-4d09-9e31-1127efcd1e40", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNamespacesClient().BeginCreateOrUpdate(ctx, "examplerg", "exampleNamespaceName1", armeventgrid.Namespace{
		Location: to.Ptr("westus"),
		Properties: &armeventgrid.NamespaceProperties{
			IPAddressType: to.Ptr(armeventgrid.IPAddressTypeDualStack),
			TopicSpacesConfiguration: &armeventgrid.TopicSpacesConfiguration{
				RouteTopicResourceID: to.Ptr("/subscriptions/8f6b6269-84f2-4d09-9e31-1127efcd1e40/resourceGroups/examplerg/providers/Microsoft.EventGrid/topics/exampleTopic1"),
				State:                to.Ptr(armeventgrid.TopicSpacesConfigurationStateEnabled),
			},
		},
		Tags: map[string]*string{
			"tag1": to.Ptr("value11"),
			"tag2": to.Ptr("value22"),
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
	// res = armeventgrid.NamespacesClientCreateOrUpdateResponse{
	// 	Namespace: armeventgrid.Namespace{
	// 		Name: to.Ptr("exampleNamespaceName1"),
	// 		Type: to.Ptr("Microsoft.EventGrid/Namespaces"),
	// 		ID: to.Ptr("/subscriptions/8f6b6269-84f2-4d09-9e31-1127efcd1e40/resourceGroups/examplerg/providers/Microsoft.EventGrid/namespaces/exampleNamespaceName1"),
	// 		Location: to.Ptr("westus"),
	// 		Properties: &armeventgrid.NamespaceProperties{
	// 			ProvisioningState: to.Ptr(armeventgrid.NamespaceProvisioningStateCreating),
	// 			IPAddressType: to.Ptr(armeventgrid.IPAddressTypeDualStack),
	// 			TopicSpacesConfiguration: &armeventgrid.TopicSpacesConfiguration{
	// 				RouteTopicResourceID: to.Ptr("/subscriptions/8f6b6269-84f2-4d09-9e31-1127efcd1e40/resourceGroups/examplerg/providers/Microsoft.EventGrid/topics/exampleTopic1"),
	// 				State: to.Ptr(armeventgrid.TopicSpacesConfigurationStateEnabled),
	// 			},
	// 		},
	// 		Tags: map[string]*string{
	// 			"key1": to.Ptr("value11"),
	// 			"key2": to.Ptr("value22"),
	// 		},
	// 	},
	// }
}
