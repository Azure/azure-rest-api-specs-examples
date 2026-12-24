
/**
 * Samples for Views ListByScope.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ViewListByResourceGroup.json
     */
    /**
     * Sample code: ResourceGroupViewList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void resourceGroupViewList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.views().listByScope("subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/MYDEVTESTRG",
            com.azure.core.util.Context.NONE);
    }
}
