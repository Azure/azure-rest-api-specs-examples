package armmarketplacesaas_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/marketplace/armmarketplacesaas"
)

// Generated from example definition: 2026-04-01/SaasListAccessToken.json
func ExampleSaasSubscriptionLevelClient_ListAccessToken() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmarketplacesaas.NewClientFactory("1a950b42-75c2-44a6-ab02-fc0f840997aa", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewSaasSubscriptionLevelClient().ListAccessToken(ctx, "myResourceGroup", "mySaasResource", nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armmarketplacesaas.SaasSubscriptionLevelClientListAccessTokenResponse{
	// 	AccessTokenResult: armmarketplacesaas.AccessTokenResult{
	// 		PublisherOfferBaseURI: to.Ptr("https://contoso.com/saas"),
	// 		Token: to.Ptr("eyJ0eXAi..."),
	// 		OfferURIWithToken: to.Ptr("https://contoso.com/saas?token=eyJ0eXAi..."),
	// 		ExpiryTime: to.Ptr(time.Date(2025, time.June, 15, 11, 30, 0, 0, time.UTC)),
	// 	},
	// }
}
