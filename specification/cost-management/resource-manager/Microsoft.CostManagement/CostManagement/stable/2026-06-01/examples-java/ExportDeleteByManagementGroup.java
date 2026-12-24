
/**
 * Samples for Exports Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportDeleteByManagementGroup.json
     */
    /**
     * Sample code: ExportDeleteByManagementGroup.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportDeleteByManagementGroup(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().deleteByResourceGroupWithResponse("providers/Microsoft.Management/managementGroups/TestMG",
            "TestExport", com.azure.core.util.Context.NONE);
    }
}
