
/**
 * Samples for Exports Execute.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportRunByBillingAccount.json
     */
    /**
     * Sample code: ExportRunByBillingAccount.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportRunByBillingAccount(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().executeWithResponse("providers/Microsoft.Billing/billingAccounts/123456", "TestExport", null,
            com.azure.core.util.Context.NONE);
    }
}
