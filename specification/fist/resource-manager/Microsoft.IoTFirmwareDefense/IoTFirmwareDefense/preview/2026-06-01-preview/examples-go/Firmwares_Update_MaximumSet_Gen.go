package armiotfirmwaredefense_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/iotfirmwaredefense/armiotfirmwaredefense/v2"
)

// Generated from example definition: 2026-06-01-preview/Firmwares_Update_MaximumSet_Gen.json
func ExampleFirmwaresClient_Update_firmwaresUpdateMaximumSetGenGeneratedByMaximumSetRule() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armiotfirmwaredefense.NewClientFactory("00000000-0000-0000-0000-000000000000", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewFirmwaresClient().Update(ctx, "rgiotfirmwaredefense", "exampleWorkspaceName", "00000000-0000-0000-0000-000000000000", armiotfirmwaredefense.FirmwareUpdateDefinition{
		Properties: &armiotfirmwaredefense.FirmwareProperties{
			FileName: to.Ptr("FileNameThatWasUploaded.bin"),
			Vendor:   to.Ptr("ExampleVendorName"),
			Model:    to.Ptr("ExampleModelOfDevice"),
			Version:  to.Ptr("1.0.0"),
			FileSize: to.Ptr[int64](30),
			Status:   to.Ptr(armiotfirmwaredefense.StatusPending),
			StatusMessages: []*armiotfirmwaredefense.StatusMessage{
				{
					ErrorCode: to.Ptr[int64](5),
					Message:   to.Ptr("Firmware image contained some file systems that are not supported for extraction so results may be incomplete."),
				},
			},
			Description: to.Ptr("User provided description of the firmware."),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armiotfirmwaredefense.FirmwaresClientUpdateResponse{
	// 	Firmware: armiotfirmwaredefense.Firmware{
	// 		Properties: &armiotfirmwaredefense.FirmwareProperties{
	// 			FileName: to.Ptr("FileNameThatWasUploaded.bin"),
	// 			Vendor: to.Ptr("ExampleVendorName"),
	// 			Model: to.Ptr("ExampleModelOfDevice"),
	// 			Version: to.Ptr("1.0.0"),
	// 			FileSize: to.Ptr[int64](30),
	// 			Status: to.Ptr(armiotfirmwaredefense.StatusPending),
	// 			StatusMessages: []*armiotfirmwaredefense.StatusMessage{
	// 				{
	// 					ErrorCode: to.Ptr[int64](5),
	// 					Message: to.Ptr("Firmware image contained some file systems that are not supported for extraction so results may be incomplete."),
	// 				},
	// 			},
	// 			Description: to.Ptr("User provided description of the firmware."),
	// 			ProvisioningState: to.Ptr(armiotfirmwaredefense.ProvisioningStateSucceeded),
	// 		},
	// 		ID: to.Ptr("/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/ResourceGroupName/providers/Microsoft.IoTFirmwareDefense/workspaces/WorkspaceName/firmwares/00000000-0000-0000-0000-000000000000"),
	// 		Name: to.Ptr("00000000-0000-0000-0000-000000000000"),
	// 		Type: to.Ptr("Microsoft.IoTFirmwareDefense/workspaces/firmwares"),
	// 		SystemData: &armiotfirmwaredefense.SystemData{
	// 			CreatedBy: to.Ptr("UserName"),
	// 			CreatedByType: to.Ptr(armiotfirmwaredefense.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2024, time.June, 13, 15, 22, 45, 940000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("UserName"),
	// 			LastModifiedByType: to.Ptr(armiotfirmwaredefense.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2024, time.June, 13, 15, 22, 45, 940000000, time.UTC)),
	// 		},
	// 	},
	// }
}
