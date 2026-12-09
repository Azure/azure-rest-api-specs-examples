package armbulkactions_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armbulkactions"
)

// Generated from example definition: 2026-10-16/BulkCreateCustom_Create_NamePrefix.json
func ExampleBulkCreateCustomClient_BeginCreate_createVirtualMachinesWithGeneratedNamesAndPerVMZones() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armbulkactions.NewClientFactory("57018409-63ae-4ec4-91ef-57bafe128d74", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewBulkCreateCustomClient().BeginCreate(ctx, "rg-bulk-create", "eastus", "7a647154-67a1-4c1f-9fad-5e8db7f7155c", armbulkactions.LocationBasedBulkCreateCustom{
		Zones: []*string{
			to.Ptr("1"),
		},
		Properties: &armbulkactions.BulkCreateCustomProperties{
			Capacity:     to.Ptr[int32](2),
			CapacityType: to.Ptr(armbulkactions.CapacityTypeVM),
			ComputeProfile: &armbulkactions.ComputeProfile{
				ComputeAPIVersion: to.Ptr("2024-11-01"),
				VirtualMachineProfile: &armbulkactions.BulkactionVMProperties{
					HardwareProfile: &armbulkactions.HardwareProfile{
						VMSize: to.Ptr("Standard_D2s_v5"),
					},
					StorageProfile: &armbulkactions.StorageProfile{
						ImageReference: &armbulkactions.ImageReference{
							Publisher: to.Ptr("Canonical"),
							Offer:     to.Ptr("0001-com-ubuntu-server-jammy"),
							SKU:       to.Ptr("22_04-lts-gen2"),
							Version:   to.Ptr("latest"),
						},
						OSDisk: &armbulkactions.OSDisk{
							CreateOption: to.Ptr(armbulkactions.DiskCreateOptionTypesFromImage),
							ManagedDisk: &armbulkactions.ManagedDiskParametersContent{
								StorageAccountType: to.Ptr(armbulkactions.StorageAccountTypesPremiumLRS),
							},
							DeleteOption: to.Ptr(armbulkactions.DiskDeleteOptionTypesDelete),
						},
					},
					OSProfile: &armbulkactions.OSProfile{
						ComputerName:  to.Ptr("batchvm"),
						AdminUsername: to.Ptr("azureuser"),
						LinuxConfiguration: &armbulkactions.LinuxConfiguration{
							DisablePasswordAuthentication: to.Ptr(true),
							SSH: &armbulkactions.SSHConfiguration{
								PublicKeys: []*armbulkactions.SSHPublicKey{
									{
										Path:    to.Ptr("/home/azureuser/.ssh/authorized_keys"),
										KeyData: to.Ptr("ssh-rsa <your-public-key>"),
									},
								},
							},
							ProvisionVMAgent: to.Ptr(true),
							PatchSettings: &armbulkactions.LinuxPatchSettings{
								PatchMode:      to.Ptr(armbulkactions.LinuxVMGuestPatchModeAutomaticByPlatform),
								AssessmentMode: to.Ptr(armbulkactions.LinuxPatchAssessmentModeAutomaticByPlatform),
							},
						},
					},
					NetworkProfile: &armbulkactions.NetworkProfile{
						NetworkAPIVersion: to.Ptr(armbulkactions.NetworkAPIVersion20221101),
						NetworkInterfaceConfigurations: []*armbulkactions.VirtualMachineNetworkInterfaceConfiguration{
							{
								Name: to.Ptr("vm-nic"),
								Properties: &armbulkactions.VirtualMachineNetworkInterfaceConfigurationProperties{
									Primary:      to.Ptr(true),
									DeleteOption: to.Ptr(armbulkactions.DeleteOptionsDelete),
									IPConfigurations: []*armbulkactions.VirtualMachineNetworkInterfaceIPConfiguration{
										{
											Name: to.Ptr("ipconfig"),
											Properties: &armbulkactions.VirtualMachineNetworkInterfaceIPConfigurationProperties{
												Primary: to.Ptr(true),
												Subnet: &armbulkactions.SubResource{
													ID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Network/virtualNetworks/batch-vnet/subnets/default"),
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
			OverridesProfile: &armbulkactions.BulkCreateCustomOverridesProfile{
				VirtualMachineNamePrefix: to.Ptr("batch-worker"),
				Overrides: []*armbulkactions.BulkCreateCustomOverride{
					{
						Zone: to.Ptr("1"),
						Tags: map[string]*string{
							"partition": to.Ptr("first"),
						},
					},
					{
						Zone: to.Ptr("2"),
						Tags: map[string]*string{
							"partition": to.Ptr("second"),
						},
					},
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
	// res = armbulkactions.BulkCreateCustomClientCreateResponse{
	// 	LocationBasedBulkCreateCustom: armbulkactions.LocationBasedBulkCreateCustom{
	// 		ID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Compute/locations/eastus/bulkCreateCustom/7a647154-67a1-4c1f-9fad-5e8db7f7155c"),
	// 		Name: to.Ptr("7a647154-67a1-4c1f-9fad-5e8db7f7155c"),
	// 		Type: to.Ptr("Microsoft.Compute/locations/bulkCreateCustom"),
	// 		Zones: []*string{
	// 			to.Ptr("1"),
	// 		},
	// 		Properties: &armbulkactions.BulkCreateCustomProperties{
	// 			Capacity: to.Ptr[int32](2),
	// 			CapacityType: to.Ptr(armbulkactions.CapacityTypeVM),
	// 			ComputeProfile: &armbulkactions.ComputeProfile{
	// 				ComputeAPIVersion: to.Ptr("2024-11-01"),
	// 				VirtualMachineProfile: &armbulkactions.BulkactionVMProperties{
	// 					HardwareProfile: &armbulkactions.HardwareProfile{
	// 						VMSize: to.Ptr("Standard_D2s_v5"),
	// 					},
	// 					StorageProfile: &armbulkactions.StorageProfile{
	// 						ImageReference: &armbulkactions.ImageReference{
	// 							Publisher: to.Ptr("Canonical"),
	// 							Offer: to.Ptr("0001-com-ubuntu-server-jammy"),
	// 							SKU: to.Ptr("22_04-lts-gen2"),
	// 							Version: to.Ptr("latest"),
	// 						},
	// 						OSDisk: &armbulkactions.OSDisk{
	// 							CreateOption: to.Ptr(armbulkactions.DiskCreateOptionTypesFromImage),
	// 							ManagedDisk: &armbulkactions.ManagedDiskParametersContent{
	// 								StorageAccountType: to.Ptr(armbulkactions.StorageAccountTypesPremiumLRS),
	// 							},
	// 							DeleteOption: to.Ptr(armbulkactions.DiskDeleteOptionTypesDelete),
	// 						},
	// 					},
	// 					OSProfile: &armbulkactions.OSProfile{
	// 						ComputerName: to.Ptr("batchvm"),
	// 						AdminUsername: to.Ptr("azureuser"),
	// 						LinuxConfiguration: &armbulkactions.LinuxConfiguration{
	// 							DisablePasswordAuthentication: to.Ptr(true),
	// 							SSH: &armbulkactions.SSHConfiguration{
	// 								PublicKeys: []*armbulkactions.SSHPublicKey{
	// 									{
	// 										Path: to.Ptr("/home/azureuser/.ssh/authorized_keys"),
	// 										KeyData: to.Ptr("ssh-rsa <your-public-key>"),
	// 									},
	// 								},
	// 							},
	// 							ProvisionVMAgent: to.Ptr(true),
	// 							PatchSettings: &armbulkactions.LinuxPatchSettings{
	// 								PatchMode: to.Ptr(armbulkactions.LinuxVMGuestPatchModeAutomaticByPlatform),
	// 								AssessmentMode: to.Ptr(armbulkactions.LinuxPatchAssessmentModeAutomaticByPlatform),
	// 							},
	// 						},
	// 					},
	// 					NetworkProfile: &armbulkactions.NetworkProfile{
	// 						NetworkAPIVersion: to.Ptr(armbulkactions.NetworkAPIVersion20221101),
	// 						NetworkInterfaceConfigurations: []*armbulkactions.VirtualMachineNetworkInterfaceConfiguration{
	// 							{
	// 								Name: to.Ptr("vm-nic"),
	// 								Properties: &armbulkactions.VirtualMachineNetworkInterfaceConfigurationProperties{
	// 									Primary: to.Ptr(true),
	// 									DeleteOption: to.Ptr(armbulkactions.DeleteOptionsDelete),
	// 									IPConfigurations: []*armbulkactions.VirtualMachineNetworkInterfaceIPConfiguration{
	// 										{
	// 											Name: to.Ptr("ipconfig"),
	// 											Properties: &armbulkactions.VirtualMachineNetworkInterfaceIPConfigurationProperties{
	// 												Primary: to.Ptr(true),
	// 												Subnet: &armbulkactions.SubResource{
	// 													ID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Network/virtualNetworks/batch-vnet/subnets/default"),
	// 												},
	// 											},
	// 										},
	// 									},
	// 								},
	// 							},
	// 						},
	// 					},
	// 				},
	// 			},
	// 			CreatedTime: to.Ptr(time.Date(2026, time.October, 16, 10, 0, 0, 0, time.UTC)),
	// 			ProvisioningState: to.Ptr(armbulkactions.ProvisioningStateSucceeded),
	// 			Resources: []*armbulkactions.BulkCreateCustomResource{
	// 				{
	// 					VirtualMachineInfo: &armbulkactions.BulkCreateCustomVirtualMachineInfo{
	// 						Name: to.Ptr("batch-worker_0"),
	// 						VMSize: to.Ptr("Standard_D2s_v5"),
	// 						Zone: to.Ptr("1"),
	// 					},
	// 				},
	// 				{
	// 					VirtualMachineInfo: &armbulkactions.BulkCreateCustomVirtualMachineInfo{
	// 						Name: to.Ptr("batch-worker_1"),
	// 						VMSize: to.Ptr("Standard_D2s_v5"),
	// 						Zone: to.Ptr("2"),
	// 					},
	// 				},
	// 			},
	// 		},
	// 	},
	// }
}
