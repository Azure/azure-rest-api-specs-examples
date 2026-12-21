package armmaps_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/maps/armmaps/v2"
)

// Generated from example definition: 2026-12-01/UpdateAccountEncryption.json
func ExampleAccountsClient_BeginUpdate_updateAccountEncryption() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmaps.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewAccountsClient().BeginUpdate(ctx, "myResourceGroup", "myMapsAccount", armmaps.AccountUpdateParameters{
		Identity: &armmaps.ManagedServiceIdentity{
			Type: to.Ptr(armmaps.ManagedServiceIdentityTypeSystemAssigned),
			UserAssignedIdentities: map[string]*armmaps.UserAssignedIdentity{
				"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/identityName": nil,
			},
		},
		Properties: &armmaps.AccountUpdateProperties{
			Encryption: &armmaps.Encryption{
				CustomerManagedKeyEncryption: &armmaps.CustomerManagedKeyEncryption{
					KeyEncryptionKeyIdentity: &armmaps.KeyEncryptionKeyIdentity{
						IdentityType: to.Ptr(armmaps.KeyEncryptionKeyIdentityTypeSystemAssignedIdentity),
					},
					KeyEncryptionKeyURL: to.Ptr("https://contosovault.vault.azure.net/keys/contosokek"),
				},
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
	// res = armmaps.AccountsClientUpdateResponse{
	// 	Account: armmaps.Account{
	// 		Name: to.Ptr("myMapsAccount"),
	// 		Type: to.Ptr("Microsoft.Maps/accounts"),
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.Maps/accounts/myMapsAccount"),
	// 		Identity: &armmaps.ManagedServiceIdentity{
	// 			Type: to.Ptr(armmaps.ManagedServiceIdentityTypeSystemAssigned),
	// 			PrincipalID: to.Ptr("77f72dac-e0aa-484e-9acd-e5e7075310ef"),
	// 			TenantID: to.Ptr("06006684-60c1-4954-a20c-ffd8fbea7276"),
	// 			UserAssignedIdentities: map[string]*armmaps.UserAssignedIdentity{
	// 				"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/identityName": &armmaps.UserAssignedIdentity{
	// 					ClientID: to.Ptr("b602d315-01b5-4265-af23-859edc4f2431"),
	// 					PrincipalID: to.Ptr("ac287332-364a-41d9-a567-9ad86b9fc299"),
	// 				},
	// 			},
	// 		},
	// 		Kind: to.Ptr(armmaps.KindGen2),
	// 		Location: to.Ptr("eastus"),
	// 		Properties: &armmaps.AccountProperties{
	// 			Encryption: &armmaps.Encryption{
	// 				CustomerManagedKeyEncryption: &armmaps.CustomerManagedKeyEncryption{
	// 					KeyEncryptionKeyIdentity: &armmaps.KeyEncryptionKeyIdentity{
	// 						IdentityType: to.Ptr(armmaps.KeyEncryptionKeyIdentityTypeSystemAssignedIdentity),
	// 					},
	// 					KeyEncryptionKeyURL: to.Ptr("https://contosovault.vault.azure.net/keys/contosokek"),
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armmaps.ResourceProvisioningStateSucceeded),
	// 			UniqueID: to.Ptr("b2e763e6-d6f3-4858-9e2b-7cf8df85c593"),
	// 		},
	// 		SKU: &armmaps.SKU{
	// 			Name: to.Ptr(armmaps.NameG2),
	// 			Tier: to.Ptr("Standard"),
	// 		},
	// 		SystemData: &armmaps.SystemData{
	// 			CreatedAt: to.Ptr(time.Date(2021, time.July, 2, 1, 1, 1, 107505600, time.UTC)),
	// 			CreatedBy: to.Ptr("8f4c2d2a-7c67-4f65-9f8a-2a9a14345678"),
	// 			CreatedByType: to.Ptr(armmaps.CreatedByTypeApplication),
	// 			LastModifiedAt: to.Ptr(time.Date(2021, time.July, 2, 1, 1, 1, 107505600, time.UTC)),
	// 			LastModifiedBy: to.Ptr("9a5d3e3b-8d78-4a76-af9b-3bab25456789"),
	// 			LastModifiedByType: to.Ptr(armmaps.CreatedByTypeApplication),
	// 		},
	// 	},
	// }
}
