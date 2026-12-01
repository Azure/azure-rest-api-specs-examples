
/**
 * Samples for ReservationRecommendations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationRecommendationsByBillingAccountFilterByScope.json
     */
    /**
     * Sample code: ReservationRecommendationsByBillingAccountFilterForScope.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationRecommendationsByBillingAccountFilterForScope(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationRecommendations().list("providers/Microsoft.Billing/billingAccounts/123456",
            "properties/scope eq 'Single'", com.azure.core.util.Context.NONE);
    }
}
