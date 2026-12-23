
/**
 * Samples for Exports List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportsGetByManagementGroup.json
     */
    /**
     * Sample code: ExportsGetByManagementGroup.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        exportsGetByManagementGroup(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().listWithResponse("providers/Microsoft.Management/managementGroups/TestMG", null,
            com.azure.core.util.Context.NONE);
    }
}
