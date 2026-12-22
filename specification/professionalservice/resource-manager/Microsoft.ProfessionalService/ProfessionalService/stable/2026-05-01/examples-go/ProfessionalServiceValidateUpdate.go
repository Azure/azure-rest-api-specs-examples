package armmarketplaceprofessionalservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplaceprofessionalservice"
)

// Generated from example definition: 2026-05-01/ProfessionalServiceValidateUpdate.json
func ExampleProfessionalServiceSubscriptionLevelClient_ValidateUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplaceprofessionalservice.NewClientFactory("1a950b42-75c2-44a6-ab02-fc0f840997aa", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewProfessionalServiceSubscriptionLevelClient().ValidateUpdate(ctx, "myResourceGroup", "myPsResource", armmarketplaceprofessionalservice.ProfessionalServiceResourceUpdate{
		Tags: map[string]*string{
			"environment": to.Ptr("production"),
			"costCenter":  to.Ptr("CC-4820"),
		},
		Properties: &armmarketplaceprofessionalservice.ProfessionalServiceResourceUpdateProperties{
			Quantity: to.Ptr[int64](2),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armmarketplaceprofessionalservice.ProfessionalServiceSubscriptionLevelClientValidateUpdateResponse{
	// 	ResourceValidationResult: armmarketplaceprofessionalservice.ResourceValidationResult{
	// 		IsValid: to.Ptr(true),
	// 		Details: []*armmarketplaceprofessionalservice.ResourceValidationError{
	// 		},
	// 	},
	// }
}
