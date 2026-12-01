
/**
 * Samples for LotsOperation ListByBillingProfile.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/LotsListByBillingProfile.json
     */
    /**
     * Sample code: LotsListByBillingProfile.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void lotsListByBillingProfile(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.lotsOperations().listByBillingProfile("1234:5678", "2468", com.azure.core.util.Context.NONE);
    }
}
