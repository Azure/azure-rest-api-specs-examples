package armpanngfw_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/paloaltonetworksngfw/armpanngfw/v2"
)

// Generated from example definition: 2026-07-29-preview/LocalRulestacks_listSecurityServices_MaximumSet_Gen.json
func ExampleLocalRulestacksClient_ListSecurityServices_localRulestacksListSecurityServicesMaximumSetGen() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armpanngfw.NewClientFactory("2bf4a339-294d-4c25-b0b2-ef649e9f5c27", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewLocalRulestacksClient().ListSecurityServices(ctx, "rgopenapi", "lrs1", armpanngfw.SecurityServicesTypeEnum("localRulestacks"), &armpanngfw.LocalRulestacksClientListSecurityServicesOptions{
		Skip: to.Ptr("a6a321"),
		Top:  to.Ptr[int32](20)})
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armpanngfw.LocalRulestacksClientListSecurityServicesResponse{
	// 	SecurityServicesResponse: armpanngfw.SecurityServicesResponse{
	// 		NextLink: to.Ptr("a5324fa34"),
	// 		Value: &armpanngfw.SecurityServicesTypeList{
	// 			Type: to.Ptr("localRulestacks"),
	// 			Entry: []*armpanngfw.NameDescriptionObject{
	// 				{
	// 					Name: to.Ptr("aaaaaaaaaa"),
	// 					Description: to.Ptr("aaaaaaaaaaaa"),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
