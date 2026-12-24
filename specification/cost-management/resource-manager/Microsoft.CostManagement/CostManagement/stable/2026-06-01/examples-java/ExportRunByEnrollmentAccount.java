
/**
 * Samples for Exports Execute.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportRunByEnrollmentAccount.json
     */
    /**
     * Sample code: ExportRunByEnrollmentAccount.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportRunByEnrollmentAccount(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().executeWithResponse("providers/Microsoft.Billing/billingAccounts/100/enrollmentAccounts/456",
            "TestExport", null, com.azure.core.util.Context.NONE);
    }
}
