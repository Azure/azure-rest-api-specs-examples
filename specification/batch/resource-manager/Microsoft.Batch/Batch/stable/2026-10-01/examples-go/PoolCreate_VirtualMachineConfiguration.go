package armbatch_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/batch/armbatch/v5"
)

// Generated from example definition: 2026-10-01/PoolCreate_VirtualMachineConfiguration.json
func ExamplePoolClient_Create_createPoolFullVirtualMachineConfiguration() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armbatch.NewClientFactory("12345678-1234-1234-1234-123456789012", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewPoolClient().Create(ctx, "default-azurebatch-japaneast", "sampleacct", "testpool", armbatch.Pool{
		Properties: &armbatch.PoolProperties{
			DeploymentConfiguration: &armbatch.DeploymentConfiguration{
				VirtualMachineConfiguration: &armbatch.VirtualMachineConfiguration{
					DataDisks: []*armbatch.DataDisk{
						{
							Caching:    to.Ptr(armbatch.CachingTypeReadWrite),
							DiskSizeGB: to.Ptr[int32](30),
							Lun:        to.Ptr[int32](0),
							ManagedDisk: &armbatch.ManagedDisk{
								StorageAccountType: to.Ptr(armbatch.StorageAccountTypeStandardSSDLRS),
							},
						},
						{
							Caching:    to.Ptr(armbatch.CachingTypeNone),
							DiskSizeGB: to.Ptr[int32](200),
							Lun:        to.Ptr[int32](1),
							ManagedDisk: &armbatch.ManagedDisk{
								StorageAccountType: to.Ptr(armbatch.StorageAccountTypePremiumLRS),
							},
						},
					},
					DiskEncryptionConfiguration: &armbatch.DiskEncryptionConfiguration{
						Targets: []*armbatch.DiskEncryptionTarget{
							to.Ptr(armbatch.DiskEncryptionTargetOsDisk),
							to.Ptr(armbatch.DiskEncryptionTargetTemporaryDisk),
						},
					},
					ImageReference: &armbatch.ImageReference{
						Offer:     to.Ptr("WindowsServer"),
						Publisher: to.Ptr("MicrosoftWindowsServer"),
						SKU:       to.Ptr("2016-Datacenter-SmallDisk"),
						Version:   to.Ptr("latest"),
					},
					LicenseType:    to.Ptr("Windows_Server"),
					NodeAgentSKUID: to.Ptr("batch.node.windows amd64"),
					NodePlacementConfiguration: &armbatch.NodePlacementConfiguration{
						Policy: to.Ptr(armbatch.NodePlacementPolicyTypeZonal),
					},
					OSDisk: &armbatch.OSDisk{
						EphemeralOSDiskSettings: &armbatch.DiffDiskSettings{
							Placement: to.Ptr("CacheDisk"),
						},
					},
					WindowsConfiguration: &armbatch.WindowsConfiguration{
						EnableAutomaticUpdates: to.Ptr(false),
					},
				},
			},
			NetworkConfiguration: &armbatch.NetworkConfiguration{
				EndpointConfiguration: &armbatch.PoolEndpointConfiguration{
					InboundNatPools: []*armbatch.InboundNatPool{
						{
							Name:                   to.Ptr("testnat"),
							BackendPort:            to.Ptr[int32](12001),
							FrontendPortRangeEnd:   to.Ptr[int32](15100),
							FrontendPortRangeStart: to.Ptr[int32](15000),
							NetworkSecurityGroupRules: []*armbatch.NetworkSecurityGroupRule{
								{
									Access:              to.Ptr(armbatch.NetworkSecurityGroupRuleAccessAllow),
									Priority:            to.Ptr[int32](150),
									SourceAddressPrefix: to.Ptr("192.100.12.45"),
									SourcePortRanges: []*string{
										to.Ptr("1"),
										to.Ptr("2"),
									},
								},
								{
									Access:              to.Ptr(armbatch.NetworkSecurityGroupRuleAccessDeny),
									Priority:            to.Ptr[int32](3500),
									SourceAddressPrefix: to.Ptr("*"),
									SourcePortRanges: []*string{
										to.Ptr("*"),
									},
								},
							},
							Protocol: to.Ptr(armbatch.InboundEndpointProtocolTCP),
						},
					},
				},
			},
			ScaleSettings: &armbatch.ScaleSettings{
				AutoScale: &armbatch.AutoScaleSettings{
					EvaluationInterval: to.Ptr("PT5M"),
					Formula:            to.Ptr("$TargetDedicatedNodes=1"),
				},
			},
			VMSize: to.Ptr("STANDARD_D4"),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armbatch.PoolClientCreateResponse{
	// 	ETag: to.Ptr("W/\"0x8D4EDFEBFADF4AB\""),
	// 	Pool: armbatch.Pool{
	// 		Name: to.Ptr("testpool"),
	// 		Type: to.Ptr("Microsoft.Batch/batchAccounts/pools"),
	// 		ID: to.Ptr("/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/default-azurebatch-japaneast/providers/Microsoft.Batch/batchAccounts/sampleacct/pools/testpool"),
	// 		Properties: &armbatch.PoolProperties{
	// 			AllocationState: to.Ptr(armbatch.AllocationStateResizing),
	// 			AllocationStateTransitionTime: to.Ptr(time.Date(2017, time.August, 28, 10, 22, 55, 940727500, time.UTC)),
	// 			CreationTime: to.Ptr(time.Date(2017, time.August, 28, 10, 22, 55, 940727500, time.UTC)),
	// 			CurrentDedicatedNodes: to.Ptr[int32](0),
	// 			CurrentLowPriorityNodes: to.Ptr[int32](0),
	// 			DeploymentConfiguration: &armbatch.DeploymentConfiguration{
	// 				VirtualMachineConfiguration: &armbatch.VirtualMachineConfiguration{
	// 					DataDisks: []*armbatch.DataDisk{
	// 						{
	// 							Caching: to.Ptr(armbatch.CachingTypeReadWrite),
	// 							DiskSizeGB: to.Ptr[int32](30),
	// 							Lun: to.Ptr[int32](0),
	// 							ManagedDisk: &armbatch.ManagedDisk{
	// 								StorageAccountType: to.Ptr(armbatch.StorageAccountTypeStandardSSDLRS),
	// 							},
	// 						},
	// 						{
	// 							Caching: to.Ptr(armbatch.CachingTypeNone),
	// 							DiskSizeGB: to.Ptr[int32](200),
	// 							Lun: to.Ptr[int32](1),
	// 							ManagedDisk: &armbatch.ManagedDisk{
	// 								StorageAccountType: to.Ptr(armbatch.StorageAccountTypeStandardLRS),
	// 							},
	// 						},
	// 					},
	// 					DiskEncryptionConfiguration: &armbatch.DiskEncryptionConfiguration{
	// 						Targets: []*armbatch.DiskEncryptionTarget{
	// 							to.Ptr(armbatch.DiskEncryptionTargetOsDisk),
	// 							to.Ptr(armbatch.DiskEncryptionTargetTemporaryDisk),
	// 						},
	// 					},
	// 					ImageReference: &armbatch.ImageReference{
	// 						Offer: to.Ptr("WindowsServer"),
	// 						Publisher: to.Ptr("MicrosoftWindowsServer"),
	// 						SKU: to.Ptr("2016-Datacenter-SmallDisk"),
	// 						Version: to.Ptr("latest"),
	// 					},
	// 					LicenseType: to.Ptr("Windows_Server"),
	// 					NodeAgentSKUID: to.Ptr("batch.node.windows amd64"),
	// 					NodePlacementConfiguration: &armbatch.NodePlacementConfiguration{
	// 						Policy: to.Ptr(armbatch.NodePlacementPolicyTypeZonal),
	// 					},
	// 					WindowsConfiguration: &armbatch.WindowsConfiguration{
	// 						EnableAutomaticUpdates: to.Ptr(false),
	// 					},
	// 				},
	// 			},
	// 			InterNodeCommunication: to.Ptr(armbatch.InterNodeCommunicationStateDisabled),
	// 			LastModified: to.Ptr(time.Date(2017, time.August, 28, 10, 22, 55, 940727500, time.UTC)),
	// 			NetworkConfiguration: &armbatch.NetworkConfiguration{
	// 				EndpointConfiguration: &armbatch.PoolEndpointConfiguration{
	// 					InboundNatPools: []*armbatch.InboundNatPool{
	// 						{
	// 							Name: to.Ptr("testnat"),
	// 							BackendPort: to.Ptr[int32](12001),
	// 							FrontendPortRangeEnd: to.Ptr[int32](15100),
	// 							FrontendPortRangeStart: to.Ptr[int32](15000),
	// 							NetworkSecurityGroupRules: []*armbatch.NetworkSecurityGroupRule{
	// 								{
	// 									Access: to.Ptr(armbatch.NetworkSecurityGroupRuleAccessAllow),
	// 									Priority: to.Ptr[int32](150),
	// 									SourceAddressPrefix: to.Ptr("192.100.12.45"),
	// 									SourcePortRanges: []*string{
	// 										to.Ptr("1"),
	// 										to.Ptr("2"),
	// 									},
	// 								},
	// 								{
	// 									Access: to.Ptr(armbatch.NetworkSecurityGroupRuleAccessDeny),
	// 									Priority: to.Ptr[int32](3500),
	// 									SourceAddressPrefix: to.Ptr("*"),
	// 									SourcePortRanges: []*string{
	// 										to.Ptr("*"),
	// 									},
	// 								},
	// 							},
	// 							Protocol: to.Ptr(armbatch.InboundEndpointProtocolTCP),
	// 						},
	// 					},
	// 				},
	// 			},
	// 			ProvisioningState: to.Ptr(armbatch.PoolProvisioningStateSucceeded),
	// 			ProvisioningStateTransitionTime: to.Ptr(time.Date(2017, time.August, 28, 10, 22, 55, 940727500, time.UTC)),
	// 			ScaleSettings: &armbatch.ScaleSettings{
	// 				AutoScale: &armbatch.AutoScaleSettings{
	// 					EvaluationInterval: to.Ptr("PT5M"),
	// 					Formula: to.Ptr("$TargetDedicatedNodes=1"),
	// 				},
	// 			},
	// 			TaskSchedulingPolicy: &armbatch.TaskSchedulingPolicy{
	// 				NodeFillType: to.Ptr(armbatch.ComputeNodeFillTypeSpread),
	// 			},
	// 			TaskSlotsPerNode: to.Ptr[int32](1),
	// 			VMSize: to.Ptr("STANDARD_D4"),
	// 		},
	// 	},
	// }
}
