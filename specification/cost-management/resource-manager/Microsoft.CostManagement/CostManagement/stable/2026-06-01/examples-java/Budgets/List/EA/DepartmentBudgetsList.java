
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/EA/DepartmentBudgetsList.json
     */
    /**
     * Sample code: DepartmentBudgetsList-EA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void departmentBudgetsListEA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list("providers/Microsoft.Billing/billingAccounts/123456/departments/789101", null,
            com.azure.core.util.Context.NONE);
    }
}
