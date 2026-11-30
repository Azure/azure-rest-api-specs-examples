
/**
 * Samples for ReservationRecommendations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationRecommendationsByBillingAccountForManagementGroup.json
     */
    /**
     * Sample code: ReservationRecommendationsByBillingAccountForManagementGroup.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationRecommendationsByBillingAccountForManagementGroup(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationRecommendations().list("providers/Microsoft.Billing/billingAccounts/00000000",
            "properties/scope eq 'ManagementGroup' and properties/managementGroupId eq '/providers/Microsoft.Management/managementGroups/00000000-0000-0000-0000-000000000000'",
            com.azure.core.util.Context.NONE);
    }
}
