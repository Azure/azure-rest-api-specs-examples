package armresiliencemanagement_test

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resiliencemanagement/armresiliencemanagement"
)

// Generated from example definition: 2026-11-30-preview/RecoveryConfigProfiles_Update_SqlDatabase.json
func ExampleRecoveryConfigProfilesClient_BeginUpdate_recoveryConfigProfilesUpdateSqlDatabase() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armresiliencemanagement.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewRecoveryConfigProfilesClient().BeginUpdate(ctx, "contoso-service-group", "cyber-plan", "sql-database-default", armresiliencemanagement.RecoveryConfigProfile{
		Properties: &armresiliencemanagement.RecoveryConfigProfileProperties{
			WorkloadConfig: &armresiliencemanagement.WorkloadConfig{
				WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeSQLDatabaseInAzureVM),
			},
			RecoveryPointPolicy: &armresiliencemanagement.RecoveryPointPolicy{
				Type:             to.Ptr(armresiliencemanagement.RecoveryPointPolicyTypeRandom),
				LookbackDuration: to.Ptr("P10D"),
				BackupType: []*armresiliencemanagement.BackupType{
					to.Ptr(armresiliencemanagement.BackupTypeStreaming),
					to.Ptr(armresiliencemanagement.BackupTypeSnapshot),
				},
				RecoveryPointHealthStatus: to.Ptr(armresiliencemanagement.RecoveryPointHealthStatusHealthyOnly),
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
	// res = armresiliencemanagement.RecoveryConfigProfilesClientUpdateResponse{
	// 	RecoveryConfigProfile: armresiliencemanagement.RecoveryConfigProfile{
	// 		ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/contoso-service-group/providers/Microsoft.AzureResilienceManagement/recoveryPlans/cyber-plan/recoveryConfigProfiles/sql-database-default"),
	// 		Name: to.Ptr("sql-database-default"),
	// 		Type: to.Ptr("Microsoft.AzureResilienceManagement/recoveryPlans/recoveryConfigProfiles"),
	// 		Properties: &armresiliencemanagement.RecoveryConfigProfileProperties{
	// 			WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeSQLDatabaseInAzureVM),
	// 			TargetScope: &armresiliencemanagement.TargetScope{
	// 				SubscriptionID: to.Ptr("12345678-1234-1234-1234-123456789012"),
	// 				Location: to.Ptr("eastus2"),
	// 			},
	// 			WorkloadConfig: &armresiliencemanagement.WorkloadConfig{
	// 				WorkloadType: to.Ptr(armresiliencemanagement.WorkloadTypeSQLDatabaseInAzureVM),
	// 			},
	// 			RecoveryPointPolicy: &armresiliencemanagement.RecoveryPointPolicy{
	// 				Type: to.Ptr(armresiliencemanagement.RecoveryPointPolicyTypeRandom),
	// 				LookbackDuration: to.Ptr("P10D"),
	// 				BackupType: []*armresiliencemanagement.BackupType{
	// 					to.Ptr(armresiliencemanagement.BackupTypeStreaming),
	// 					to.Ptr(armresiliencemanagement.BackupTypeSnapshot),
	// 				},
	// 				RecoveryPointHealthStatus: to.Ptr(armresiliencemanagement.RecoveryPointHealthStatusHealthyOnly),
	// 			},
	// 			ProvisioningState: to.Ptr(armresiliencemanagement.ProvisioningStateSucceeded),
	// 		},
	// 	},
	// }
}
