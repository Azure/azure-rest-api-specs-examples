
/**
 * Samples for LotsOperation ListByCustomer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/LotsListByCustomerWithFilters.json
     */
    /**
     * Sample code: LotsListByCustomerWithFilter.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void lotsListByCustomerWithFilter(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.lotsOperations().listByCustomer("1234:5678", "1234:5678",
            "status eq 'active' AND source eq 'consumptioncommitment'", com.azure.core.util.Context.NONE);
    }
}
