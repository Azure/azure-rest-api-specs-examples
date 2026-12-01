
/**
 * Samples for LotsOperation ListByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/LotsListByBillingAccountWithFilters-Contributor.json
     */
    /**
     * Sample code: LotsListByBillingAccountWithStatusFilter-Contributor.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void lotsListByBillingAccountWithStatusFilterContributor(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.lotsOperations().listByBillingAccount("1234:5678",
            "status eq 'active' AND source eq 'consumptioncommitment'", com.azure.core.util.Context.NONE);
    }
}
