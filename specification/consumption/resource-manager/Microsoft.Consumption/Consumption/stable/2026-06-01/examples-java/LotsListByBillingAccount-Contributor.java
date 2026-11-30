
/**
 * Samples for LotsOperation ListByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/LotsListByBillingAccount-Contributor.json
     */
    /**
     * Sample code: LotsListByBillingAccount-Contributor.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        lotsListByBillingAccountContributor(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.lotsOperations().listByBillingAccount("1234:5678", null, com.azure.core.util.Context.NONE);
    }
}
