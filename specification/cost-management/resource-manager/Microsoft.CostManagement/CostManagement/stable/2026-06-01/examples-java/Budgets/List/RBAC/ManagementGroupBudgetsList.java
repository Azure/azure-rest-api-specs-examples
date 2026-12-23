
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/RBAC/ManagementGroupBudgetsList.json
     */
    /**
     * Sample code: ManagementGroupBudgetsList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        managementGroupBudgetsList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list("Microsoft.Management/managementGroups/MYDEVTESTMG", null,
            com.azure.core.util.Context.NONE);
    }
}
