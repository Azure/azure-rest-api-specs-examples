
/**
 * Samples for Credits Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/CreditSummaryByBillingProfile.json
     */
    /**
     * Sample code: CreditSummaryByBillingProfile.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void creditSummaryByBillingProfile(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.credits().getWithResponse("1234:5678", "2468", com.azure.core.util.Context.NONE);
    }
}
