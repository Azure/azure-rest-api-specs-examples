package armapplicationinsights_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/applicationinsights/armapplicationinsights/v2"
)

// Generated from example definition: 2015-05-01/AnnotationsGet.json
func ExampleAnnotationsClient_Get() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armapplicationinsights.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewAnnotationsClient().Get(ctx, "my-resource-group", "my-component", "444e2c08-274a-4bbb-a89e-d77bb720f44a", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armapplicationinsights.AnnotationsClientGetResponse{
	// 	AnnotationArray: []*armapplicationinsights.Annotation{
	// 		{
	// 			AnnotationName: to.Ptr("TestAnnotation"),
	// 			Category: to.Ptr("Text"),
	// 			EventTime: to.Ptr(time.Date(2018, time.January, 31, 13, 41, 38, 657000000, time.UTC)),
	// 			ID: to.Ptr("444e2c08-274a-4bbb-a89e-d77bb720f44a"),
	// 			Properties: to.Ptr("{\"Comments\":\"Testing\",\"Label\":\"Success\"}"),
	// 		},
	// 	},
	// }
}
