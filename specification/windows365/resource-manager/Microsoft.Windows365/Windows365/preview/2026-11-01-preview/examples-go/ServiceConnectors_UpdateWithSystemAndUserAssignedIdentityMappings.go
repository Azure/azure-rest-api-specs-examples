package armwindows365serviceconnector_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/windows365/armwindows365serviceconnector"
)

// Generated from example definition: 2026-11-01-preview/ServiceConnectors_UpdateWithSystemAndUserAssignedIdentityMappings.json
func ExampleServiceConnectorClient_Update_updateTargetResourceMappingsUsingExistingSystemAssignedAndUserAssignedIdentities() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armwindows365serviceconnector.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewServiceConnectorClient().Update(ctx, "rg1", "connector1", armwindows365serviceconnector.ServiceConnectorUpdate{
		Properties: &armwindows365serviceconnector.ServiceConnectorUpdateProperties{
			TargetResourceIdentityMappings: []*armwindows365serviceconnector.TargetResourceIdentityMapping{
				{
					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-1"),
					PrincipalID:      to.Ptr("11111111-1111-4111-8111-111111111111"),
				},
				{
					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-2"),
					PrincipalID:      to.Ptr("11111111-1111-4111-8111-111111111111"),
				},
				{
					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-3"),
					PrincipalID:      to.Ptr("22222222-2222-4222-8222-222222222222"),
				},
				{
					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-4"),
					PrincipalID:      to.Ptr("33333333-3333-4333-8333-333333333333"),
				},
			},
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armwindows365serviceconnector.ServiceConnectorClientUpdateResponse{
	// 	ServiceConnector: armwindows365serviceconnector.ServiceConnector{
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Windows365/serviceConnectors/connector1"),
	// 		Name: to.Ptr("connector1"),
	// 		Type: to.Ptr("Microsoft.Windows365/serviceConnectors"),
	// 		Location: to.Ptr("eastus2"),
	// 		Identity: &armwindows365serviceconnector.ManagedServiceIdentity{
	// 			Type: to.Ptr(armwindows365serviceconnector.ManagedServiceIdentityType("SystemAssigned, UserAssigned")),
	// 			PrincipalID: to.Ptr("11111111-1111-4111-8111-111111111111"),
	// 			TenantID: to.Ptr("66666666-6666-4666-8666-666666666666"),
	// 			UserAssignedIdentities: map[string]*armwindows365serviceconnector.UserAssignedIdentity{
	// 				"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ManagedIdentity/userAssignedIdentities/connector-identity-1": &armwindows365serviceconnector.UserAssignedIdentity{
	// 					ClientID: to.Ptr("44444444-4444-4444-8444-444444444444"),
	// 					PrincipalID: to.Ptr("22222222-2222-4222-8222-222222222222"),
	// 				},
	// 				"/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.ManagedIdentity/userAssignedIdentities/connector-identity-2": &armwindows365serviceconnector.UserAssignedIdentity{
	// 					ClientID: to.Ptr("55555555-5555-4555-8555-555555555555"),
	// 					PrincipalID: to.Ptr("33333333-3333-4333-8333-333333333333"),
	// 				},
	// 			},
	// 		},
	// 		Properties: &armwindows365serviceconnector.ServiceConnectorProperties{
	// 			ProvisioningState: to.Ptr(armwindows365serviceconnector.ResourceProvisioningStateSucceeded),
	// 			TargetResourceIdentityMappings: []*armwindows365serviceconnector.TargetResourceIdentityMapping{
	// 				{
	// 					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-1"),
	// 					PrincipalID: to.Ptr("11111111-1111-4111-8111-111111111111"),
	// 				},
	// 				{
	// 					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-2"),
	// 					PrincipalID: to.Ptr("11111111-1111-4111-8111-111111111111"),
	// 				},
	// 				{
	// 					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-3"),
	// 					PrincipalID: to.Ptr("22222222-2222-4222-8222-222222222222"),
	// 				},
	// 				{
	// 					TargetResourceID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.KeyVault/vaults/connector-vault-4"),
	// 					PrincipalID: to.Ptr("33333333-3333-4333-8333-333333333333"),
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
