package armadvisor_test

import (
	"context"
	"log"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/advisor/armadvisor/v2"
)

// Generated from example definition: 2026-08-01-preview/PatchRecommendationStatePropertiesByServiceGroup.json
func ExampleRecommendationsClient_UpdateByServiceGroup() {
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		log.Fatalf("failed to obtain a credential: %v", err)
	}
	ctx := context.Background()
	clientFactory, err := armadvisor.NewClientFactory("<subscriptionID>", cred, nil)
	if err != nil {
		log.Fatalf("failed to create client: %v", err)
	}
	res, err := clientFactory.NewRecommendationsClient().UpdateByServiceGroup(ctx, "serviceGroupXYZ", "2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b45", armadvisor.RecommendationPatchPayload{
		Properties: &armadvisor.RecommendationStatePropertiesPayload{
			RecommendationStatus:        to.Ptr(armadvisor.RecommendationStatusPostponed),
			PostponedUntilDateTime:      to.Ptr(time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC)),
			RecommendationDismissReason: to.Ptr(armadvisor.RecommendationDismissReason("NotRelevant")),
		},
	}, nil)
	if err != nil {
		log.Fatalf("failed to finish the request: %v", err)
	}
	// You could use response here. We use blank identifier for just demo purposes.
	_ = res
	// If the HTTP response code is 200 as defined in example definition, your response structure would look as follows. Please pay attention that all the values in the output are fake values for just demo purposes.
	// res = armadvisor.RecommendationsClientUpdateByServiceGroupResponse{
	// 	ResourceRecommendationBase: armadvisor.ResourceRecommendationBase{
	// 		ID: to.Ptr("/providers/Microsoft.Management/serviceGroups/serviceGroupXYZ/providers/Microsoft.Advisor/recommendations/2e7c72b2d7987ec224a1ebae03398b0fbdaa9a5a6a762e6fcf1c806599744b45"),
	// 		Name: to.Ptr("bd27ddc6-1312-4067-b4af-cbb45e32cfd7"),
	// 		Properties: &armadvisor.RecommendationProperties{
	// 			Category: to.Ptr(armadvisor.CategorySecurity),
	// 			Impact: to.Ptr(armadvisor.ImpactMedium),
	// 			ImpactedField: to.Ptr("Microsoft.Management/serviceGroups"),
	// 			ImpactedValue: to.Ptr("serviceGroupXYZ"),
	// 			CriticalityScore: to.Ptr("0.85"),
	// 			Criticality: to.Ptr("High"),
	// 			ScoreChangedAt: to.Ptr("2026-08-01T00:00:00Z"),
	// 			ServiceGroupID: to.Ptr("/providers/Microsoft.Management/serviceGroups/serviceGroupXYZ"),
	// 			Savings: &armadvisor.ResourceRecommendationSavings{
	// 				ProviderCurrency: to.Ptr("USD"),
	// 				BillingCurrency: to.Ptr("EUR"),
	// 				IsDirectChannel: to.Ptr(true),
	// 				ResourceDeletedOn: to.Ptr(time.Date(2026, time.August, 6, 8, 42, 29, 471000000, time.UTC)),
	// 				Retail: &armadvisor.ResourceRecommendationSavingsDetails{
	// 					PotentialSavings: to.Ptr[float64](0),
	// 					PotentialSavingsInBillingCurrency: to.Ptr[float64](0),
	// 					WastedTillDate: to.Ptr[float64](40),
	// 					WastedTillDateInBillingCurrency: to.Ptr[float64](50),
	// 					RealizedSavings: to.Ptr[float64](40),
	// 					RealizedSavingsInBillingCurrency: to.Ptr[float64](50),
	// 				},
	// 				Contracted: &armadvisor.ResourceRecommendationSavingsDetails{
	// 					PotentialSavings: to.Ptr[float64](0),
	// 					PotentialSavingsInBillingCurrency: to.Ptr[float64](0),
	// 					WastedTillDate: to.Ptr[float64](40),
	// 					WastedTillDateInBillingCurrency: to.Ptr[float64](50),
	// 					RealizedSavings: to.Ptr[float64](40),
	// 					RealizedSavingsInBillingCurrency: to.Ptr[float64](50),
	// 				},
	// 			},
	// 			RecommendationStatus: to.Ptr(armadvisor.RecommendationStatusPostponed),
	// 			RecommendationDismissReason: to.Ptr(armadvisor.RecommendationDismissReason("NotRelevant")),
	// 			PostponedUntilDateTime: to.Ptr(time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC)),
	// 			LastRefreshed: to.Ptr(time.Date(2024, time.August, 1, 19, 5, 0, 0, time.UTC)),
	// 			LastUpdated: to.Ptr(time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC)),
	// 			Risk: to.Ptr(armadvisor.RiskWarning),
	// 			ShortDescription: &armadvisor.ShortDescription{
	// 				Problem: to.Ptr("Monitoring agent should be installed on your machines"),
	// 				Solution: to.Ptr("Monitoring agent should be installed on your machines"),
	// 			},
	// 			Remediation: map[string]any{
	// 				"additionalProperties": map[string]any{
	// 					"httpMethod": "POST",
	// 					"uri": "uri",
	// 					"details": "link to document",
	// 				},
	// 			},
	// 			ResourceMetadata: &armadvisor.ResourceMetadata{
	// 				ResourceID: to.Ptr("/providers/Microsoft.Management/serviceGroups/serviceGroupXYZ"),
	// 				Source: to.Ptr("/providers/Microsoft.Management/serviceGroups/serviceGroupXYZ/providers/Microsoft.Security/assessments/15e912ef-221a-4efe-80d2-df5671cdd5f5"),
	// 				Action: map[string]any{
	// 					"additionalProperties": map[string]any{
	// 						"actionType": "Document",
	// 						"link": "https://link3",
	// 						"caption": "Enable Soft Delete to protect blob data",
	// 						"description": "Enable Soft Delete to protect blob data",
	// 					},
	// 					"metadata": map[string]any{
	// 						"id": "/providers/Microsoft.Management/serviceGroups/serviceGroupXYZ",
	// 					},
	// 				},
	// 				Singular: to.Ptr("Availability set"),
	// 				Plural: to.Ptr("Availability sets"),
	// 			},
	// 			Actions: []map[string]any{
	// 				map[string]any{
	// 					"additionalProperties": map[string]any{
	// 						"actionType": "Document",
	// 						"link": "https://link1",
	// 						"caption": "Enable Soft Delete to protect blob data",
	// 						"description": "Enable Soft Delete to protect blob data",
	// 					},
	// 					"metadata": map[string]any{
	// 						"id": "/providers/Microsoft.Management/serviceGroups/serviceGroupXYZ",
	// 					},
	// 				},
	// 			},
	// 			Description: to.Ptr("After enabling Soft Delete, deleted data transitions to a soft deleted state instead of being permanently deleted. When data is overwritten, a soft deleted snapshot is generated to save the state of the overwritten data. You can configure the amount of time soft deleted data is recoverable before it permanently expires."),
	// 			Label: to.Ptr("Enable Soft Delete"),
	// 			LearnMoreLink: to.Ptr("https://link2"),
	// 			PotentialBenefits: to.Ptr("Save and recover your data when blobs or blob snapshots are accidentally overwritten or deleted"),
	// 		},
	// 		Type: to.Ptr("Microsoft.Advisor/recommendations"),
	// 	},
	// }
}
