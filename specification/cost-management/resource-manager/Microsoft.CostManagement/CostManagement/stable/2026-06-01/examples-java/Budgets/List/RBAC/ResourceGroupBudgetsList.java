
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/RBAC/ResourceGroupBudgetsList.json
     */
    /**
     * Sample code: ResourceGroupBudgetsList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        resourceGroupBudgetsList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list("subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/MYDEVTESTRG", null,
            com.azure.core.util.Context.NONE);
    }
}
