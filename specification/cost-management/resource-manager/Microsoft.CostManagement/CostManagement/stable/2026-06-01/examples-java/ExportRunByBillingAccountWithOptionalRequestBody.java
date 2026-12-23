
/**
 * Samples for Exports Execute.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportRunByBillingAccountWithOptionalRequestBody.json
     */
    /**
     * Sample code: ExportRunByBillingAccountWithOptionalRequestBody.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void exportRunByBillingAccountWithOptionalRequestBody(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().executeWithResponse("providers/Microsoft.Billing/billingAccounts/123456", "TestExport", null,
            com.azure.core.util.Context.NONE);
    }
}
