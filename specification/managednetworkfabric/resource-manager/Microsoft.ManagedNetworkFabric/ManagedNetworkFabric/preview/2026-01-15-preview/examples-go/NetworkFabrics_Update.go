package armmanagednetworkfabric_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/managednetworkfabric/armmanagednetworkfabric/v3"
)

// Generated from example definition: 2026-01-15-preview/NetworkFabrics_Update.json
func ExampleNetworkFabricsClient_BeginUpdate_networkFabricsUpdateMaximumSetGen() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmanagednetworkfabric.NewClientFactory("0000ABCD-0A0B-0000-0000-000000ABCDEF", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewNetworkFabricsClient().BeginUpdate(ctx, "example-rg", "example-fabric", armmanagednetworkfabric.NetworkFabricPatch{
		Tags: map[string]*string{
			"keyId": to.Ptr("keyValue"),
		},
		Identity: &armmanagednetworkfabric.ManagedServiceIdentityPatch{
			Type: to.Ptr(armmanagednetworkfabric.ManagedServiceIdentityTypeNone),
			UserAssignedIdentities: map[string]*armmanagednetworkfabric.UserAssignedIdentity{
				"key872": {},
			},
		},
		Properties: &armmanagednetworkfabric.NetworkFabricPatchProperties{
			Annotation:         to.Ptr("annotation1"),
			RackCount:          to.Ptr[int32](6),
			ServerCountPerRack: to.Ptr[int32](10),
			IPv4Prefix:         to.Ptr("10.18.0.0/17"),
			IPv6Prefix:         to.Ptr("3FFE:FFFF:0:CD40::/60"),
			FabricASN:          to.Ptr[int64](12345),
			StorageAccountConfiguration: &armmanagednetworkfabric.StorageAccountPatchConfiguration{
				StorageAccountID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.Storage/storageAccounts/nfStorage"),
				StorageAccountIdentity: &armmanagednetworkfabric.IdentitySelectorPatch{
					IdentityType:                   to.Ptr(armmanagednetworkfabric.ManagedServiceIdentitySelectorTypeUserAssignedIdentity),
					UserAssignedIdentityResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789abc/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/my-id"),
				},
			},
			FeatureFlags: []*armmanagednetworkfabric.FeatureFlagProperties{
				{
					FeatureFlagName:  to.Ptr("uniqueRdConfiguration"),
					FeatureFlagValue: to.Ptr("Enabled"),
				},
			},
			TerminalServerConfiguration: &armmanagednetworkfabric.TerminalServerPatchConfiguration{
				Username:            to.Ptr("username1"),
				Password:            to.Ptr("xxxxxxxx"),
				SerialNumber:        to.Ptr("1234567"),
				PrimaryIPv4Prefix:   to.Ptr("10.0.0.12/30"),
				PrimaryIPv6Prefix:   to.Ptr("4FFE:FFFF:0:CD30::a8/127"),
				SecondaryIPv4Prefix: to.Ptr("40.0.0.14/30"),
				SecondaryIPv6Prefix: to.Ptr("6FFE:FFFF:0:CD30::ac/127"),
			},
			ManagementNetworkConfiguration: &armmanagednetworkfabric.ManagementNetworkPatchConfiguration{
				InfrastructureVPNConfiguration: &armmanagednetworkfabric.VPNConfigurationPatchableProperties{
					NetworkToNetworkInterconnectID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric/networkToNetworkInterconnects/example-nni"),
					PeeringOption:                  to.Ptr(armmanagednetworkfabric.PeeringOptionOptionA),
					OptionBProperties: &armmanagednetworkfabric.VPNOptionBPatchProperties{
						ImportRouteTargets: []*string{
							to.Ptr("65046:10050"),
						},
						ExportRouteTargets: []*string{
							to.Ptr("65046:10050"),
						},
						RouteTargets: &armmanagednetworkfabric.RouteTargetPatchInformation{
							ImportIPv4RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
							ImportIPv6RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
							ExportIPv4RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
							ExportIPv6RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
						},
					},
					OptionAProperties: &armmanagednetworkfabric.VPNOptionAPatchProperties{
						Mtu:     to.Ptr[int32](1501),
						VlanID:  to.Ptr[int32](3001),
						PeerASN: to.Ptr[int64](1235),
						BfdConfiguration: &armmanagednetworkfabric.BfdPatchConfiguration{
							IntervalInMilliSeconds: to.Ptr[int32](300),
							Multiplier:             to.Ptr[int32](10),
						},
						PrimaryIPv4Prefix:   to.Ptr("10.0.0.12/30"),
						PrimaryIPv6Prefix:   to.Ptr("4FFE:FFFF:0:CD30::a8/127"),
						SecondaryIPv4Prefix: to.Ptr("20.0.0.13/30"),
						SecondaryIPv6Prefix: to.Ptr("6FFE:FFFF:0:CD30::ac/127"),
					},
				},
				WorkloadVPNConfiguration: &armmanagednetworkfabric.VPNConfigurationPatchableProperties{
					NetworkToNetworkInterconnectID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric/networkToNetworkInterconnects/example-nni"),
					PeeringOption:                  to.Ptr(armmanagednetworkfabric.PeeringOptionOptionA),
					OptionBProperties: &armmanagednetworkfabric.VPNOptionBPatchProperties{
						ImportRouteTargets: []*string{
							to.Ptr("65046:10050"),
						},
						ExportRouteTargets: []*string{
							to.Ptr("65046:10050"),
						},
						RouteTargets: &armmanagednetworkfabric.RouteTargetPatchInformation{
							ImportIPv4RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
							ImportIPv6RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
							ExportIPv4RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
							ExportIPv6RouteTargets: []*string{
								to.Ptr("65046:10050"),
							},
						},
					},
					OptionAProperties: &armmanagednetworkfabric.VPNOptionAPatchProperties{
						Mtu:     to.Ptr[int32](1500),
						VlanID:  to.Ptr[int32](3000),
						PeerASN: to.Ptr[int64](61234),
						BfdConfiguration: &armmanagednetworkfabric.BfdPatchConfiguration{
							IntervalInMilliSeconds: to.Ptr[int32](300),
							Multiplier:             to.Ptr[int32](10),
						},
						PrimaryIPv4Prefix:   to.Ptr("10.0.0.14/30"),
						PrimaryIPv6Prefix:   to.Ptr("2FFE:FFFF:0:CD30::a7/126"),
						SecondaryIPv4Prefix: to.Ptr("10.0.0.15/30"),
						SecondaryIPv6Prefix: to.Ptr("2FFE:FFFF:0:CD30::ac/126"),
					},
				},
			},
			UpgradeProfile: []*armmanagednetworkfabric.UpgradeProfilePropertiesPatchProperties{
				{
					PreUpgradeProfile: &armmanagednetworkfabric.PreUpgradeProfilePatchProperties{
						MaxEnteringMaintenanceTimeoutInSeconds: to.Ptr[int32](300),
					},
					PostUpgradeProfile: &armmanagednetworkfabric.PostUpgradeProfilePatchProperties{
						MaxExitingMaintenanceTimeoutInSeconds: to.Ptr[int32](3000),
						MlagReloadDelayTimeoutInSeconds:       to.Ptr[int32](900),
					},
				},
			},
			HardwareAlertThreshold: to.Ptr[int32](43),
			ControlPlaneACLs: []*string{
				to.Ptr("/subscriptions/xxxxxx/resourceGroups/resourcegroupname/providers/Microsoft.ManagedNetworkFabric/accessControlLists/example-acl"),
			},
			TrustedIPPrefixes: []*string{
				to.Ptr("/subscriptions/xxxxxx/resourceGroups/resourcegroupname/providers/Microsoft.ManagedNetworkFabric/ipPrefixes/example-prefix"),
			},
			UniqueRdConfiguration: &armmanagednetworkfabric.UniqueRouteDistinguisherPatchProperties{
				UniqueRdConfigurationState:           to.Ptr(armmanagednetworkfabric.UniqueRouteDistinguisherConfigurationStateEnabled),
				NniDerivedUniqueRdConfigurationState: to.Ptr(armmanagednetworkfabric.NNIDerivedUniqueRouteDistinguisherConfigurationStateEnabled),
			},
			QosConfiguration: &armmanagednetworkfabric.QosPatchProperties{
				QosConfigurationState: to.Ptr(armmanagednetworkfabric.QosConfigurationStateEnabled),
			},
			SecretArchiveSettings: &armmanagednetworkfabric.SecretArchivePatchSettings{
				AssociatedIdentity: &armmanagednetworkfabric.IdentitySelectorPatch{
					IdentityType:                   to.Ptr(armmanagednetworkfabric.ManagedServiceIdentitySelectorTypeUserAssignedIdentity),
					UserAssignedIdentityResourceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourcegroups/example-rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/example-identity"),
				},
				VaultURI: to.Ptr("https://myvault.vault.azure.net/"),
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
	// res = armmanagednetworkfabric.NetworkFabricsClientUpdateResponse{
	// 	NetworkFabric: armmanagednetworkfabric.NetworkFabric{
	// 		Properties: &armmanagednetworkfabric.NetworkFabricProperties{
	// 			Annotation: to.Ptr("annotation"),
	// 			NetworkFabricSKU: to.Ptr("M4-A400-A100-C16-aa"),
	// 			FabricVersion: to.Ptr("version1"),
	// 			RouterIDs: []*string{
	// 				to.Ptr("routerId"),
	// 			},
	// 			StorageAccountConfiguration: &armmanagednetworkfabric.StorageAccountConfiguration{
	// 				StorageAccountID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.Storage/storageAccounts/nfStorage"),
	// 				StorageAccountIdentity: &armmanagednetworkfabric.IdentitySelector{
	// 					IdentityType: to.Ptr(armmanagednetworkfabric.ManagedServiceIdentitySelectorTypeUserAssignedIdentity),
	// 					UserAssignedIdentityResourceID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789abc/resourceGroups/myResourceGroup/providers/Microsoft.ManagedIdentity/userAssignedIdentities/my-id"),
	// 				},
	// 			},
	// 			FabricLocks: []*armmanagednetworkfabric.FabricLockProperties{
	// 				{
	// 					LockState: to.Ptr(armmanagednetworkfabric.LockConfigurationStateEnabled),
	// 					LockType: to.Ptr(armmanagednetworkfabric.NetworkFabricLockTypeConfiguration),
	// 				},
	// 			},
	// 			FeatureFlags: []*armmanagednetworkfabric.FeatureFlagProperties{
	// 				{
	// 					FeatureFlagName: to.Ptr("uniqueRdConfiguration"),
	// 					FeatureFlagValue: to.Ptr("Enabled"),
	// 				},
	// 			},
	// 			NetworkFabricControllerID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabricControllers/example-fabricController"),
	// 			RackCount: to.Ptr[int32](4),
	// 			ServerCountPerRack: to.Ptr[int32](8),
	// 			StorageArrayCount: to.Ptr[int32](1),
	// 			IPv4Prefix: to.Ptr("10.18.0.0/19"),
	// 			IPv6Prefix: to.Ptr("3FFE:FFFF:0:CD40::/59"),
	// 			FabricASN: to.Ptr[int64](29249),
	// 			NetworkBootstrapDeviceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkBootstrapDevices/example-bootstrapDevice"),
	// 			TerminalServerConfiguration: &armmanagednetworkfabric.TerminalServerConfiguration{
	// 				Username: to.Ptr("username"),
	// 				SerialNumber: to.Ptr("123456"),
	// 				PrimaryIPv4Prefix: to.Ptr("10.0.0.12/30"),
	// 				PrimaryIPv6Prefix: to.Ptr("4FFE:FFFF:0:CD30::a8/127"),
	// 				SecondaryIPv4Prefix: to.Ptr("40.0.0.14/30"),
	// 				SecondaryIPv6Prefix: to.Ptr("6FFE:FFFF:0:CD30::ac/127"),
	// 				NetworkDeviceID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkDevices/example-networkDevice"),
	// 			},
	// 			ManagementNetworkConfiguration: &armmanagednetworkfabric.ManagementNetworkConfigurationProperties{
	// 				InfrastructureVPNConfiguration: &armmanagednetworkfabric.VPNConfigurationProperties{
	// 					NetworkToNetworkInterconnectID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric/networkToNetworkInterconnects/example-nni"),
	// 					AdministrativeState: to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
	// 					PeeringOption: to.Ptr(armmanagednetworkfabric.PeeringOptionOptionA),
	// 					OptionBProperties: &armmanagednetworkfabric.VPNOptionBProperties{
	// 						ImportRouteTargets: []*string{
	// 							to.Ptr("65046:10050"),
	// 						},
	// 						ExportRouteTargets: []*string{
	// 							to.Ptr("65046:10050"),
	// 						},
	// 						RouteTargets: &armmanagednetworkfabric.RouteTargetInformation{
	// 							ImportIPv4RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 							ImportIPv6RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 							ExportIPv4RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 							ExportIPv6RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 						},
	// 					},
	// 					OptionAProperties: &armmanagednetworkfabric.VPNOptionAProperties{
	// 						Mtu: to.Ptr[int32](1501),
	// 						VlanID: to.Ptr[int32](3001),
	// 						PeerASN: to.Ptr[int64](1235),
	// 						BfdConfiguration: &armmanagednetworkfabric.BfdConfiguration{
	// 							AdministrativeState: to.Ptr(armmanagednetworkfabric.BfdAdministrativeStateEnabled),
	// 							IntervalInMilliSeconds: to.Ptr[int32](300),
	// 							Multiplier: to.Ptr[int32](10),
	// 						},
	// 						PrimaryIPv4Prefix: to.Ptr("10.0.0.12/30"),
	// 						PrimaryIPv6Prefix: to.Ptr("4FFE:FFFF:0:CD30::a8/127"),
	// 						SecondaryIPv4Prefix: to.Ptr("20.0.0.13/30"),
	// 						SecondaryIPv6Prefix: to.Ptr("6FFE:FFFF:0:CD30::ac/127"),
	// 					},
	// 				},
	// 				WorkloadVPNConfiguration: &armmanagednetworkfabric.VPNConfigurationProperties{
	// 					NetworkToNetworkInterconnectID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric/networkToNetworkInterconnects/example-nni"),
	// 					AdministrativeState: to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
	// 					PeeringOption: to.Ptr(armmanagednetworkfabric.PeeringOptionOptionA),
	// 					OptionBProperties: &armmanagednetworkfabric.VPNOptionBProperties{
	// 						ImportRouteTargets: []*string{
	// 							to.Ptr("65046:10050"),
	// 						},
	// 						ExportRouteTargets: []*string{
	// 							to.Ptr("65046:10050"),
	// 						},
	// 						RouteTargets: &armmanagednetworkfabric.RouteTargetInformation{
	// 							ImportIPv4RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 							ImportIPv6RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 							ExportIPv4RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 							ExportIPv6RouteTargets: []*string{
	// 								to.Ptr("65046:10050"),
	// 							},
	// 						},
	// 					},
	// 					OptionAProperties: &armmanagednetworkfabric.VPNOptionAProperties{
	// 						Mtu: to.Ptr[int32](1500),
	// 						VlanID: to.Ptr[int32](3000),
	// 						PeerASN: to.Ptr[int64](61234),
	// 						BfdConfiguration: &armmanagednetworkfabric.BfdConfiguration{
	// 							AdministrativeState: to.Ptr(armmanagednetworkfabric.BfdAdministrativeStateEnabled),
	// 							IntervalInMilliSeconds: to.Ptr[int32](300),
	// 							Multiplier: to.Ptr[int32](5),
	// 						},
	// 						PrimaryIPv4Prefix: to.Ptr("10.0.0.14/30"),
	// 						PrimaryIPv6Prefix: to.Ptr("2FFE:FFFF:0:CD30::a7/126"),
	// 						SecondaryIPv4Prefix: to.Ptr("10.0.0.15/30"),
	// 						SecondaryIPv6Prefix: to.Ptr("2FFE:FFFF:0:CD30::ac/126"),
	// 					},
	// 				},
	// 			},
	// 			Racks: []*string{
	// 				to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkRacks/example-networkRack"),
	// 			},
	// 			L2IsolationDomains: []*string{
	// 				to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/l2IsolationDomains/example-l2Domain"),
	// 			},
	// 			L3IsolationDomains: []*string{
	// 				to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/l3IsolationDomains/example-l3Domain"),
	// 			},
	// 			HardwareAlertThreshold: to.Ptr[int32](74),
	// 			ControlPlaneACLs: []*string{
	// 				to.Ptr("/subscriptions/xxxxxx/resourceGroups/resourcegroupname/providers/Microsoft.ManagedNetworkFabric/accessControlLists/example-acl"),
	// 			},
	// 			TrustedIPPrefixes: []*string{
	// 				to.Ptr("/subscriptions/xxxxxx/resourceGroups/resourcegroupname/providers/Microsoft.ManagedNetworkFabric/ipPrefixes/example-prefix"),
	// 			},
	// 			UniqueRdConfiguration: &armmanagednetworkfabric.UniqueRouteDistinguisherProperties{
	// 				UniqueRdConfigurationState: to.Ptr(armmanagednetworkfabric.UniqueRouteDistinguisherConfigurationStateEnabled),
	// 				UniqueRds: []*string{
	// 					to.Ptr("apogd"),
	// 				},
	// 				NniDerivedUniqueRdConfigurationState: to.Ptr(armmanagednetworkfabric.NNIDerivedUniqueRouteDistinguisherConfigurationStateEnabled),
	// 			},
	// 			ActiveCommitBatches: []*string{
	// 				to.Ptr("izc"),
	// 			},
	// 			AuthorizedTransceiver: &armmanagednetworkfabric.AuthorizedTransceiverProperties{
	// 				Vendor: to.Ptr("vendorX"),
	// 				Key: to.Ptr("example"),
	// 			},
	// 			ConfigurationState: to.Ptr(armmanagednetworkfabric.ConfigurationStateSucceeded),
	// 			ProvisioningState: to.Ptr(armmanagednetworkfabric.ProvisioningStateAccepted),
	// 			AdministrativeState: to.Ptr(armmanagednetworkfabric.AdministrativeStateEnabled),
	// 			OperationalState: to.Ptr(armmanagednetworkfabric.OperationalStateUp),
	// 			QosConfiguration: &armmanagednetworkfabric.QosProperties{
	// 				QosConfigurationState: to.Ptr(armmanagednetworkfabric.QosConfigurationStateEnabled),
	// 			},
	// 			UpgradeProfile: []*armmanagednetworkfabric.UpgradeProfileProperties{
	// 				{
	// 					PreUpgradeProfile: &armmanagednetworkfabric.PreUpgradeProfileProperties{
	// 						MaxEnteringMaintenanceTimeoutInSeconds: to.Ptr[int32](300),
	// 					},
	// 					PostUpgradeProfile: &armmanagednetworkfabric.PostUpgradeProfileProperties{
	// 						MaxExitingMaintenanceTimeoutInSeconds: to.Ptr[int32](3000),
	// 						MlagReloadDelayTimeoutInSeconds: to.Ptr[int32](900),
	// 					},
	// 				},
	// 			},
	// 		},
	// 		Identity: &armmanagednetworkfabric.ManagedServiceIdentity{
	// 			PrincipalID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 			TenantID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 			Type: to.Ptr(armmanagednetworkfabric.ManagedServiceIdentityTypeNone),
	// 			UserAssignedIdentities: map[string]*armmanagednetworkfabric.UserAssignedIdentity{
	// 				"key872": &armmanagednetworkfabric.UserAssignedIdentity{
	// 					PrincipalID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 					ClientID: to.Ptr("0000ABCD-0A0B-0000-0000-000000ABCDEF"),
	// 				},
	// 			},
	// 		},
	// 		Tags: map[string]*string{
	// 			"keyId": to.Ptr("keyValue"),
	// 		},
	// 		Location: to.Ptr("eastuseuap"),
	// 		ID: to.Ptr("/subscriptions/1234ABCD-0A1B-1234-5678-123456ABCDEF/resourceGroups/example-rg/providers/Microsoft.ManagedNetworkFabric/networkFabrics/example-fabric"),
	// 		Name: to.Ptr("example-fabric"),
	// 		Type: to.Ptr("Microsoft.ManagedNetworkFabric/networkFabrics"),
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
