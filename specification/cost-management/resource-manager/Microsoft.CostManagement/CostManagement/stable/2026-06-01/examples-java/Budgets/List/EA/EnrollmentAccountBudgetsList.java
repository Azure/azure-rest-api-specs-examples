
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/EA/EnrollmentAccountBudgetsList.json
     */
    /**
     * Sample code: EnrollmentAccountBudgetsList-EA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        enrollmentAccountBudgetsListEA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list("providers/Microsoft.Billing/billingAccounts/123456/enrollmentAccounts/473845", null,
            com.azure.core.util.Context.NONE);
    }
}
