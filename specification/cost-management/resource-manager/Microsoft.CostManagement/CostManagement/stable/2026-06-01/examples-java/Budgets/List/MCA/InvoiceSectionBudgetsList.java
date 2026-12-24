
/**
 * Samples for Budgets List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/List/MCA/InvoiceSectionBudgetsList.json
     */
    /**
     * Sample code: InvoiceSectionBudgetsList-MCA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        invoiceSectionBudgetsListMCA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().list(
            "providers/Microsoft.Billing/billingAccounts/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee:ffffffff-gggg-hhhh-iiii-jjjjjjjjjjjj_2023-04-01/billingProfiles/MYDEVTESTBP/invoiceSections/AAAA-BBBB-CCC-DDD",
            null, com.azure.core.util.Context.NONE);
    }
}
