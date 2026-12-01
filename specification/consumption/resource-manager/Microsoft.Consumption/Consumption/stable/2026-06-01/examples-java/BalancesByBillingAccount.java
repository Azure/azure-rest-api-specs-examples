
/**
 * Samples for Balances GetByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/BalancesByBillingAccount.json
     */
    /**
     * Sample code: Balances.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void balances(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.balances().getByBillingAccountWithResponse("123456", com.azure.core.util.Context.NONE);
    }
}
