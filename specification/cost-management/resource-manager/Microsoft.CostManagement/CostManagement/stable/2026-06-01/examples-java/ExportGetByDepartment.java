
/**
 * Samples for Exports Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportGetByDepartment.json
     */
    /**
     * Sample code: ExportGetByDepartment.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void exportGetByDepartment(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().getWithResponse("providers/Microsoft.Billing/billingAccounts/12/departments/1234",
            "TestExport", null, com.azure.core.util.Context.NONE);
    }
}
