package armconfluent_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/confluent/armconfluent/v2"
)

// Generated from example definition: 2026-10-21-preview/Organization_ActivateResource_MaximumSet_Gen.json
func ExampleOrganizationClient_BeginActivateResource_organizationActivateResourceMaximumSetGeneratedByMaximumSetRule() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armconfluent.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewOrganizationClient().BeginActivateResource(ctx, armconfluent.ActivateSaaSParameterRequest{
		SaasGUID:    to.Ptr("a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d"),
		PublisherID: to.Ptr("confluent"),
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
	// res = armconfluent.OrganizationClientActivateResourceResponse{
	// 	SaaSResourceDetailsResponse: armconfluent.SaaSResourceDetailsResponse{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/providers/Microsoft.Confluent/saasResources/contosoSaaS"),
	// 		Name: to.Ptr("contosoSaaS"),
	// 		Type: to.Ptr("Microsoft.Confluent/saasResources"),
	// 		SystemData: &armconfluent.SystemData{
	// 			CreatedBy: to.Ptr("john.doe@contoso.com"),
	// 			CreatedByType: to.Ptr(armconfluent.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2021, time.July, 22, 20, 14, 1, 830000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("john.doe@contoso.com"),
	// 			LastModifiedByType: to.Ptr(armconfluent.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2021, time.July, 22, 20, 14, 1, 830000000, time.UTC)),
	// 		},
	// 	},
	// }
}
