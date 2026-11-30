
/**
 * Samples for ReservationRecommendations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationRecommendationsByBillingAccount.json
     */
    /**
     * Sample code: ReservationRecommendationsByBillingAccount-Legacy.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationRecommendationsByBillingAccountLegacy(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationRecommendations().list("providers/Microsoft.Billing/billingAccounts/123456", null,
            com.azure.core.util.Context.NONE);
    }
}
