
/**
 * Samples for Exports Execute.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportRunByManagementGroup.json
     */
    /**
     * Sample code: ExportRunByManagementGroup.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportRunByManagementGroup(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().executeWithResponse("providers/Microsoft.Management/managementGroups/TestMG", "TestExport",
            null, com.azure.core.util.Context.NONE);
    }
}
