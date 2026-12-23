
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/MCA/BillingAccountBudgetsList-MCA-CategoryTypeFilter.json
     */
    /**
     * Sample code: BillingAccountBudgetsList-MCA-CategoryTypeFilter.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void billingAccountBudgetsListMCACategoryTypeFilter(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list(
            "providers/Microsoft.Billing/billingAccounts/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee:ffffffff-gggg-hhhh-iiii-jjjjjjjjjjjj_2023-04-01",
            "properties/category eq 'ReservationUtilization'", com.azure.core.util.Context.NONE);
    }
}
