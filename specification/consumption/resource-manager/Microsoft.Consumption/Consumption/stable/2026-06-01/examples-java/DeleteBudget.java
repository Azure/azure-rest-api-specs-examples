
/**
 * Samples for Budgets Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/DeleteBudget.json
     */
    /**
     * Sample code: DeleteBudget.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void deleteBudget(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.budgets().deleteByResourceGroupWithResponse("subscriptions/00000000-0000-0000-0000-000000000000",
            "TestBudget", com.azure.core.util.Context.NONE);
    }
}
