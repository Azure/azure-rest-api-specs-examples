
/**
 * Samples for BenefitRecommendations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/BenefitRecommendationsByBillingAccountForManagementGroup.json
     */
    /**
     * Sample code: BenefitRecommendationsManagementGroupList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void benefitRecommendationsManagementGroupList(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.benefitRecommendations().list("providers/Microsoft.Billing/billingAccounts/123456",
            "properties/scope eq 'ManagementGroup' AND properties/managementGroupId eq '/providers/Microsoft.Management/managementGroups/00000000-0000-0000-0000-000000000001' AND properties/lookBackPeriod eq 'Last7Days' AND properties/term eq 'P1Y'",
            null, "properties/usage,properties/allRecommendationDetails", com.azure.core.util.Context.NONE);
    }
}
