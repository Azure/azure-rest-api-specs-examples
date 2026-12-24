
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/EA/BillingAccountBudgetsList-EA.json
     */
    /**
     * Sample code: BillingAccountBudgetsList-EA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        billingAccountBudgetsListEA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list("providers/Microsoft.Billing/billingAccounts/123456", null,
            com.azure.core.util.Context.NONE);
    }
}
