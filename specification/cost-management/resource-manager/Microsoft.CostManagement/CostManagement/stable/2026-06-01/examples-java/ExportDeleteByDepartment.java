
/**
 * Samples for Exports Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportDeleteByDepartment.json
     */
    /**
     * Sample code: ExportDeleteByDepartment.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportDeleteByDepartment(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().deleteByResourceGroupWithResponse(
            "providers/Microsoft.Billing/billingAccounts/12/departments/1234", "TestExport",
            com.azure.core.util.Context.NONE);
    }
}
