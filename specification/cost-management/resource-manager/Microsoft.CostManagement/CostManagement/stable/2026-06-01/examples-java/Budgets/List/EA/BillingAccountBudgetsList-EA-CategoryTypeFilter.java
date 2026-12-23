
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/EA/BillingAccountBudgetsList-EA-CategoryTypeFilter.json
     */
    /**
     * Sample code: BillingAccountBudgetsList-EA-CategoryTypeFilter.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void billingAccountBudgetsListEACategoryTypeFilter(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list("providers/Microsoft.Billing/billingAccounts/123456",
            "properties/category eq 'ReservationUtilization'", com.azure.core.util.Context.NONE);
    }
}
