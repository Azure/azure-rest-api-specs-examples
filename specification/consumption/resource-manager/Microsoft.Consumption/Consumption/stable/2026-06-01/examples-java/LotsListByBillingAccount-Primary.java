
/**
 * Samples for LotsOperation ListByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/LotsListByBillingAccount-Primary.json
     */
    /**
     * Sample code: LotsListByBillingAccount-Primary.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        lotsListByBillingAccountPrimary(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.lotsOperations().listByBillingAccount("1234:5678", null, com.azure.core.util.Context.NONE);
    }
}
