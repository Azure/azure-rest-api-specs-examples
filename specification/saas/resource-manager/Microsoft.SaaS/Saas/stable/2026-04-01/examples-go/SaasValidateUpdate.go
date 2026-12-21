package armmarketplacesaas_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplacesaas"
)

// Generated from example definition: 2026-04-01/SaasValidateUpdate.json
func ExampleSaasSubscriptionLevelClient_ValidateUpdate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplacesaas.NewClientFactory("1a950b42-75c2-44a6-ab02-fc0f840997aa", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewSaasSubscriptionLevelClient().ValidateUpdate(ctx, "myResourceGroup", "mySaasResource", armmarketplacesaas.SaasResourceUpdate{
		Properties: &armmarketplacesaas.SaasResourceUpdateProperties{
			ProductCode: to.Ptr("0007150b-0000-0160-2654-64a36bcef7ba"),
			Quantity:    to.Ptr[int64](10),
			Intent:      to.Ptr(armmarketplacesaas.PatchIntentRetain),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armmarketplacesaas.SaasSubscriptionLevelClientValidateUpdateResponse{
	// 	ResourceValidationResult: armmarketplacesaas.ResourceValidationResult{
	// 		IsValid: to.Ptr(true),
	// 		Details: []*armmarketplacesaas.ResourceValidationError{
	// 		},
	// 	},
	// }
}
