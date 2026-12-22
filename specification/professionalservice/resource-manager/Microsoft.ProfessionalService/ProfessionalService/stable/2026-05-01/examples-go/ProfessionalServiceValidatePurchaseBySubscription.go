package armmarketplaceprofessionalservice_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplaceprofessionalservice"
)

// Generated from example definition: 2026-05-01/ProfessionalServiceValidatePurchaseBySubscription.json
func ExampleProfessionalServiceSubscriptionLevelGlobalClient_ValidatePurchaseBySubscription() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplaceprofessionalservice.NewClientFactory("1a950b42-75c2-44a6-ab02-fc0f840997aa", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewProfessionalServiceSubscriptionLevelGlobalClient().ValidatePurchaseBySubscription(ctx, armmarketplaceprofessionalservice.ProfessionalServicePurchaseValidationRequest{
		Location: to.Ptr("global"),
		Properties: &armmarketplaceprofessionalservice.ProfessionalServicePurchaseValidationProperties{
			Name:        to.Ptr("myPsResource"),
			Quantity:    to.Ptr[int64](1),
			AutoRenew:   to.Ptr(false),
			Storefront:  to.Ptr("AzurePortal"),
			QuoteID:     to.Ptr("11d0b05ae5a5"),
			ProductCode: to.Ptr("0009ffc0-0000-0160-886c-6ed856eaff86"),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armmarketplaceprofessionalservice.ProfessionalServiceSubscriptionLevelGlobalClientValidatePurchaseBySubscriptionResponse{
	// 	ResourceValidationResult: armmarketplaceprofessionalservice.ResourceValidationResult{
	// 		IsValid: to.Ptr(false),
	// 		Details: []*armmarketplaceprofessionalservice.ResourceValidationError{
	// 			{
	// 				Code: to.Ptr("SubscriptionTypeNotSupported"),
	// 				Message: to.Ptr("The current Azure subscription offer type cannot purchase Professional Service offers."),
	// 			},
	// 		},
	// 	},
	// }
}
