
/**
 * Samples for Exports GetExecutionHistory.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportRunHistoryGetByDepartment.json
     */
    /**
     * Sample code: ExportRunHistoryGetByDepartment.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportRunHistoryGetByDepartment(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().getExecutionHistoryWithResponse(
            "providers/Microsoft.Billing/billingAccounts/12/departments/1234", "TestExport",
            com.azure.core.util.Context.NONE);
    }
}
