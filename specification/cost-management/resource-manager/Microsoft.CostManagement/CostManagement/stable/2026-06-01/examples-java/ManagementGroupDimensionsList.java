
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ManagementGroupDimensionsList.json
     */
    /**
     * Sample code: ManagementGroupDimensionsList-Legacy.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        managementGroupDimensionsListLegacy(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list("providers/Microsoft.Management/managementGroups/MyMgId", null, null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
