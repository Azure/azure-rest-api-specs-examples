
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/MCA/CustomerBudgetsList.json
     */
    /**
     * Sample code: CustomerBudgetsList-MCA-CSP.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        customerBudgetsListMCACSP(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list(
            "providers/Microsoft.Billing/billingAccounts/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee:ffffffff-gggg-hhhh-iiii-jjjjjjjjjjjj_2023-04-01/customers/000000-1111-2222-3333-444444444444",
            null, com.azure.core.util.Context.NONE);
    }
}
