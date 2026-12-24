
/**
 * Samples for Budgets Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/Delete/DeleteBudget.json
     */
    /**
     * Sample code: DeleteBudget.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void deleteBudget(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().deleteByResourceGroupWithResponse("subscriptions/00000000-0000-0000-0000-000000000000",
            "TestBudget", com.azure.core.util.Context.NONE);
    }
}
