
/**
 * Samples for Balances GetForBillingPeriodByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/BalancesByBillingAccountForBillingPeriod.json
     */
    /**
     * Sample code: Balances.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void balances(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.balances().getForBillingPeriodByBillingAccountWithResponse("123456", "201702",
            com.azure.core.util.Context.NONE);
    }
}
