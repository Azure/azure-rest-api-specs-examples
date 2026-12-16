package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/NetworkBootstrapDevices_Create.json
func ExampleNetworkBootstrapDevicesClient_BeginCreate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("1234ABCD-0A1B-1234-5678-123456ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkBootstrapDevicesClient().BeginCreate(ctx, "example-rg", "example-device", armmanagednetworkfabric.NetworkBootstrapDevice{
		Properties: &armmanagednetworkfabric.NetworkBootstrapDeviceProperties{
			Annotation:          to.Ptr("annotation"),
			HostName:            to.Ptr("NFA-Device"),
			SerialNumber:        to.Ptr("Vendor;DCS-7280XXX-24;12.05;JPE2111XXXX"),
			NetworkDeviceSKU:    to.Ptr("DeviceSku"),
			AdministrativeState: to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
			ControlPlaneACLs: []*string{
				to.Ptr("/subscriptions/xxxxxx/resourceGroups/resourcegroupname/providers/Microsoft.ManagedNetworkFabric/accessControlLists/example-acl"),
			},
		},
		Identity: &armmanagednetworkfabric.ManagedServiceIdentity{
			Type: to.Ptr(armmanagednetworkfabric.ManagedServiceIdentityTypeNone),
			UserAssignedIdentities: map[string]*armmanagednetworkfabric.UserAssignedIdentity{
				"key3673": {},
			},
		},
		Tags:     map[string]*string{},
		Location: to.Ptr("eastuseuap"),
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
	// res = armmanagednetworkfabric.NetworkBootstrapDevicesClientCreateResponse{
	// 	NetworkBootstrapDevice: armmanagednetworkfabric.NetworkBootstrapDevice{
	// 		Properties: &armmanagednetworkfabric.NetworkBootstrapDeviceProperties{
	// 			Annotation: to.Ptr("annotation"),
	// 			HostName: to.Ptr("NFA-Device"),
	// 			SerialNumber: to.Ptr("Vendor;DCS-7280XXX-24;12.05;JPE2111XXXX"),
	// 			NetworkDeviceSKU: to.Ptr("DeviceSku"),
	// 			AdministrativeState: to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
	// 			OperationalState: to.Ptr(armmanagednetworkfabric.OperationalStateUp),
	// 			Version: to.Ptr("1.0"),
	// 			NetworkFabricID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 			SecondaryManagementIPv4Address: to.Ptr("10.10.10.10"),
	// 			DhcpV4ServerIPAddress: to.Ptr("10.10.10.10"),
	// 			PrimaryManagementIPv6Address: to.Ptr("2F::1/100"),
	// 			SecondaryManagementIPv6Address: to.Ptr("2F::1/100"),
	// 			ProvisioningState: to.Ptr(armmanagednetworkfabric.ProvisioningStateAccepted),
	// 			PrimaryManagementIPv4Address: to.Ptr("10.10.10.10"),
	// 			ConfigurationState: to.Ptr(armmanagednetworkfabric.ConfigurationStateSucceeded),
	// 			ControlPlaneACLs: []*string{
	// 				to.Ptr("/subscriptions/xxxxxx/resourceGroups/resourcegroupname/providers/Microsoft.ManagedNetworkFabric/accessControlLists/example-acl"),
	// 			},
	// 			SecretRotationStatus: []*armmanagednetworkfabric.SecretRotationStatus{
	// 				{
	// 					LastRotationTime: to.Ptr(time.Date(2025, time.August, 9, 4, 51, 41, 251000000, time.UTC)),
	// 					SynchronizationStatus: to.Ptr(armmanagednetworkfabric.SynchronizationStatusInSync),
	// 					SecretArchiveReference: &armmanagednetworkfabric.SecretArchiveReference{
	// 						KeyVaultURI: to.Ptr("https://example-kv.vault.azure.net/secrets/example-secret-1/7e61b8efbcdd4e28963560dba3021df7"),
	// 						KeyVaultID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.KeyVault/vaults/example-kv"),
	// 						SecretName: to.Ptr("example-secret-1"),
	// 						SecretVersion: to.Ptr("7e61b8efbcdd4e28963560dba3021df7"),
	// 					},
	// 					SecretType: to.Ptr("Admin user password"),
	// 				},
	// 				{
	// 					LastRotationTime: to.Ptr(time.Date(2025, time.August, 9, 2, 32, 12, 904000000, time.UTC)),
	// 					SynchronizationStatus: to.Ptr(armmanagednetworkfabric.SynchronizationStatusOutOfSync),
	// 					SecretArchiveReference: &armmanagednetworkfabric.SecretArchiveReference{
	// 						KeyVaultURI: to.Ptr("https://example-kv.vault.azure.net/secrets/example-secret-2/11a536561da34d6b8b452d880df58f3a"),
	// 						KeyVaultID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.KeyVault/vaults/example-kv"),
	// 						SecretName: to.Ptr("example-secret-2"),
	// 						SecretVersion: to.Ptr("11a536561da34d6b8b452d880df58f3a"),
	// 					},
	// 					SecretType: to.Ptr("AzureOperatorRW user password"),
	// 				},
	// 				{
	// 					LastRotationTime: to.Ptr(time.Date(2025, time.August, 9, 2, 32, 12, 904000000, time.UTC)),
	// 					SynchronizationStatus: to.Ptr(armmanagednetworkfabric.SynchronizationStatusSynchronizing),
	// 					SecretArchiveReference: &armmanagednetworkfabric.SecretArchiveReference{
	// 						KeyVaultURI: to.Ptr("https://example-kv.vault.azure.net/secrets/example-secret-3/22b646561da34d6b8b452d880df69a4b"),
	// 						KeyVaultID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.KeyVault/vaults/example-kv"),
	// 						SecretName: to.Ptr("example-secret-3"),
	// 						SecretVersion: to.Ptr("22b646561da34d6b8b452d880df69a4b"),
	// 					},
	// 					SecretType: to.Ptr("AzureOperatorRO user password"),
	// 				},
	// 			},
	// 		},
	// 		Identity: &armmanagednetworkfabric.ManagedServiceIdentity{
	// 			PrincipalID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 			TenantID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 			Type: to.Ptr(armmanagednetworkfabric.ManagedServiceIdentityTypeNone),
	// 			UserAssignedIdentities: map[string]*armmanagednetworkfabric.UserAssignedIdentity{
	// 				"key3673": &armmanagednetworkfabric.UserAssignedIdentity{
	// 					PrincipalID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 					ClientID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 				},
	// 			},
	// 		},
	// 		Tags: map[string]*string{
	// 		},
	// 		Location: to.Ptr("eastuseuap"),
	// 		ID: to.Ptr("/Subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkBootstrapDevices/example-device"),
	// 		Name: to.Ptr("example-device"),
	// 		Type: to.Ptr("microsoft.managednetworkfabric/networkbootstrapdevices"),
	// 		SystemData: &armmanagednetworkfabric.SystemData{
	// 			CreatedBy: to.Ptr("email@address.com"),
	// 			CreatedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2023, time.June, 9, 4, 51, 41, 251000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("UserId"),
	// 			LastModifiedByType: to.Ptr(armmanagednetworkfabric.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2023, time.June, 9, 4, 51, 41, 251000000, time.UTC)),
	// 		},
	// 	},
	// }
}
