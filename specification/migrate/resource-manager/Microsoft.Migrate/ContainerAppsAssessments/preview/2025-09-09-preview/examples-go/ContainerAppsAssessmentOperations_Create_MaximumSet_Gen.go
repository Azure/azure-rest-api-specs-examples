package armmigratecontainerappsassessments_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/migrate/armmigratecontainerappsassessments"
)

// Generated from example definition: 2025-09-09-preview/ContainerAppsAssessmentOperations_Create_MaximumSet_Gen.json
func ExampleContainerAppsAssessmentOperationsClient_BeginCreate() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armmigratecontainerappsassessments.NewClientFactory("572C3D3F-425D-4AE8-A935-72631EADDE56", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	poller, err := clientFactory.NewContainerAppsAssessmentOperationsClient().BeginCreate(ctx, "rgcontainerAppsAssessments", "testProject", "testcontainerAppsAssessment", armmigratecontainerappsassessments.ContainerAppsAssessment{
		Properties: &armmigratecontainerappsassessments.ContainerAppsAssessmentProperties{
			Scope: &armmigratecontainerappsassessments.Scope{
				ScopeType:               to.Ptr(armmigratecontainerappsassessments.ScopeTypeServerGroupID),
				ServerGroupID:           to.Ptr("this-will-be-a-valid-arm-id"),
				AzureResourceGraphQuery: to.Ptr("zyhczkubwaqjqrmyithugmedmtdjxb"),
			},
			Settings: &armmigratecontainerappsassessments.ContainerAppsAssessmentSettings{
				AzureLocation:      to.Ptr("EastUS"),
				Currency:           to.Ptr(armmigratecontainerappsassessments.AzureCurrencyUSD),
				ScalingFactor:      to.Ptr[float32](20),
				DiscountPercentage: to.Ptr[float32](14),
				SizingCriterion:    to.Ptr(armmigratecontainerappsassessments.AssessmentSizingCriterionPerformanceBased),
				PerformanceData: &armmigratecontainerappsassessments.PerformanceData{
					Percentile:        to.Ptr(armmigratecontainerappsassessments.Percentile("Unknown")),
					TimeRange:         to.Ptr(armmigratecontainerappsassessments.TimeRangeDay),
					PerfDataStartTime: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
					PerfDataEndTime:   to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
				},
				SavingsSettings: &armmigratecontainerappsassessments.SavingsSettings{
					SavingsOptions: to.Ptr(armmigratecontainerappsassessments.SavingsOptionsNone),
					AzureOfferCode: to.Ptr(armmigratecontainerappsassessments.AzureOfferUnknown),
				},
				BillingSettings: &armmigratecontainerappsassessments.BillingSettings{
					LicensingProgram: to.Ptr(armmigratecontainerappsassessments.LicensingProgramEA),
					SubscriptionID:   to.Ptr("572C3D3F-425D-4AE8-A935-72631EADDE56"),
				},
				EnvironmentType:     to.Ptr(armmigratecontainerappsassessments.EnvironmentTypeProduction),
				SKU:                 to.Ptr(armmigratecontainerappsassessments.ContainerAppsWorkloadProfileSKUConsumption),
				WorkloadProfileType: to.Ptr(armmigratecontainerappsassessments.ContainerAppsWorkloadProfileTypeConsumption),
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
	// res = armmigratecontainerappsassessments.ContainerAppsAssessmentOperationsClientCreateResponse{
	// 	ContainerAppsAssessment: armmigratecontainerappsassessments.ContainerAppsAssessment{
	// 		Properties: &armmigratecontainerappsassessments.ContainerAppsAssessmentProperties{
	// 			ProvisioningState: to.Ptr(armmigratecontainerappsassessments.ProvisioningStateSucceeded),
	// 			Scope: &armmigratecontainerappsassessments.Scope{
	// 				ScopeType: to.Ptr(armmigratecontainerappsassessments.ScopeTypeServerGroupID),
	// 				ServerGroupID: to.Ptr("this-will-be-a-valid-arm-id"),
	// 				AzureResourceGraphQuery: to.Ptr("zyhczkubwaqjqrmyithugmedmtdjxb"),
	// 			},
	// 			Settings: &armmigratecontainerappsassessments.ContainerAppsAssessmentSettings{
	// 				AzureLocation: to.Ptr("EastUS"),
	// 				Currency: to.Ptr(armmigratecontainerappsassessments.AzureCurrencyUSD),
	// 				ScalingFactor: to.Ptr[float32](20),
	// 				DiscountPercentage: to.Ptr[float32](14),
	// 				SizingCriterion: to.Ptr(armmigratecontainerappsassessments.AssessmentSizingCriterionPerformanceBased),
	// 				PerformanceData: &armmigratecontainerappsassessments.PerformanceData{
	// 					Percentile: to.Ptr(armmigratecontainerappsassessments.Percentile("Unknown")),
	// 					TimeRange: to.Ptr(armmigratecontainerappsassessments.TimeRangeDay),
	// 					PerfDataStartTime: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
	// 					PerfDataEndTime: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
	// 				},
	// 				SavingsSettings: &armmigratecontainerappsassessments.SavingsSettings{
	// 					SavingsOptions: to.Ptr(armmigratecontainerappsassessments.SavingsOptionsNone),
	// 					AzureOfferCode: to.Ptr(armmigratecontainerappsassessments.AzureOfferUnknown),
	// 				},
	// 				BillingSettings: &armmigratecontainerappsassessments.BillingSettings{
	// 					LicensingProgram: to.Ptr(armmigratecontainerappsassessments.LicensingProgramEA),
	// 					SubscriptionID: to.Ptr("572C3D3F-425D-4AE8-A935-72631EADDE56"),
	// 				},
	// 				EnvironmentType: to.Ptr(armmigratecontainerappsassessments.EnvironmentTypeProduction),
	// 				SKU: to.Ptr(armmigratecontainerappsassessments.ContainerAppsWorkloadProfileSKUConsumption),
	// 				WorkloadProfileType: to.Ptr(armmigratecontainerappsassessments.ContainerAppsWorkloadProfileTypeConsumption),
	// 			},
	// 			Details: &armmigratecontainerappsassessments.AssessmentDetails{
	// 				ConfidenceRatingInPercentage: to.Ptr[float32](1),
	// 				PricesTimestamp: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
	// 				CreatedTimestamp: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
	// 				UpdatedTimestamp: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 9, 242000000, time.UTC)),
	// 				Status: to.Ptr(armmigratecontainerappsassessments.AssessmentStatusCompleted),
	// 			},
	// 		},
	// 		ID: to.Ptr("/subscriptions/572C3D3F-425D-4AE8-A935-72631EADDE56/resourceGroups/rgcontainerAppsAssessments/providers/Microsoft.Migrate/assessmentprojects/testProject/containerAppsAssessments/testcontainerAppsAssessment"),
	// 		Name: to.Ptr("testcontainerAppsAssessment"),
	// 		Type: to.Ptr("Microsoft.Migrate/assessmentProjects/containerAppsAssessments"),
	// 		SystemData: &armmigratecontainerappsassessments.SystemData{
	// 			CreatedBy: to.Ptr("rfrp"),
	// 			CreatedByType: to.Ptr(armmigratecontainerappsassessments.CreatedByTypeUser),
	// 			CreatedAt: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 8, 948000000, time.UTC)),
	// 			LastModifiedBy: to.Ptr("xwqzbue"),
	// 			LastModifiedByType: to.Ptr(armmigratecontainerappsassessments.CreatedByTypeUser),
	// 			LastModifiedAt: to.Ptr(time.Date(2025, time.February, 14, 7, 9, 8, 948000000, time.UTC)),
	// 		},
	// 	},
	// }
}
