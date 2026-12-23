
/**
 * Samples for Exports Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportDeleteByEnrollmentAccount.json
     */
    /**
     * Sample code: ExportDeleteByEnrollmentAccount.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportDeleteByEnrollmentAccount(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().deleteByResourceGroupWithResponse(
            "providers/Microsoft.Billing/billingAccounts/100/enrollmentAccounts/456", "TestExport",
            com.azure.core.util.Context.NONE);
    }
}
