package armresiliencemanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/Operations_List_MaximumSet_Gen.json
func ExampleOperationsClient_NewListPager_operationsListMaximumSet() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	pager := clientFactory.NewOperationsClient().NewListPager(nil)
	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			log.Fatalf("failed to advance page: %v", err)
		}
		for _, v := range page.Value {
			// You could use page here. We use blank identifier for just demo purposes.
			_ = v
		}
		// If the HTTP response code is 200 as defined in example definition, your page structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
		// page = armresiliencemanagement.OperationsClientListResponse{
		// 	OperationListResult: armresiliencemanagement.OperationListResult{
		// 		Value: []*armresiliencemanagement.Operation{
		// 			{
		// 				Name: to.Ptr("sagozpadovkmbtnn"),
		// 				IsDataAction: to.Ptr(true),
		// 				Display: &armresiliencemanagement.OperationDisplay{
		// 					Provider: to.Ptr("pkbwnpiymxgrfavndt"),
		// 					Resource: to.Ptr("kyrhkbaapjjtshkpjykaq"),
		// 					Operation: to.Ptr("ocsxtmkfcthwmwqgdhgichsmlz"),
		// 					Description: to.Ptr("vbayfbpezhwtclaqbyngcbodxkktao"),
		// 				},
		// 				Origin: to.Ptr(armresiliencemanagement.OriginUser),
		// 				ActionType: to.Ptr(armresiliencemanagement.ActionTypeInternal),
		// 			},
		// 		},
		// 		NextLink: to.Ptr("https://management.azure.com/providers/Microsoft.AzureResilienceManagement/operations?api-version=2026-11-30-preview&$skipToken=eyJuZXh0UGFnZSI6Mn0%3D"),
		// 	},
		// }
	}
}
