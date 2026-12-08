package armbulkactions_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/compute/armbulkactions"
)

// Generated from example definition: 2026-10-16/BulkCreate_Create_Spot.json
func ExampleBulkCreateClient_BeginCreate_createTwoSpotVirtualMachinesWithASharedProfile() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armbulkactions.NewClientFactory("57018409-63ae-4ec4-91ef-57bafe128d74", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewBulkCreateClient().BeginCreate(ctx, "rg-bulk-create", "eastus", "c06999ea-a1b6-494c-9f90-47d6e081719d", armbulkactions.LocationBasedBulkCreate{
		Zones: []*string{
			to.Ptr("1"),
		},
		Properties: &armbulkactions.BulkCreateProperties{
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
					Priority:       to.Ptr(armbulkactions.PriorityTypeSpot),
					EvictionPolicy: to.Ptr(armbulkactions.EvictionPolicyDelete),
					BillingProfile: &armbulkactions.BillingProfile{
						MaxPrice: to.Ptr[float64](-1),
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
	// res = armbulkactions.BulkCreateClientCreateResponse{
	// 	LocationBasedBulkCreate: armbulkactions.LocationBasedBulkCreate{
	// 		ID: to.Ptr("/subscriptions/57018409-63ae-4ec4-91ef-57bafe128d74/resourceGroups/rg-bulk-create/providers/Microsoft.Compute/locations/eastus/bulkCreate/c06999ea-a1b6-494c-9f90-47d6e081719d"),
	// 		Name: to.Ptr("c06999ea-a1b6-494c-9f90-47d6e081719d"),
	// 		Type: to.Ptr("Microsoft.Compute/locations/bulkCreate"),
	// 		Zones: []*string{
	// 			to.Ptr("1"),
	// 		},
	// 		Properties: &armbulkactions.BulkCreateProperties{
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
	// 					Priority: to.Ptr(armbulkactions.PriorityTypeSpot),
	// 					EvictionPolicy: to.Ptr(armbulkactions.EvictionPolicyDelete),
	// 					BillingProfile: &armbulkactions.BillingProfile{
	// 						MaxPrice: to.Ptr[float64](-1),
	// 					},
	// 				},
	// 			},
	// 			CreatedTime: to.Ptr(time.Date(2026, time.October, 16, 10, 0, 0, 0, time.UTC)),
	// 			ProvisioningState: to.Ptr(armbulkactions.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
