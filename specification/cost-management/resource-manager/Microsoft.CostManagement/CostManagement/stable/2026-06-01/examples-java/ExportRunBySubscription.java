
/**
 * Samples for Exports Execute.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportRunBySubscription.json
     */
    /**
     * Sample code: ExportRunBySubscription.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void exportRunBySubscription(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().executeWithResponse("subscriptions/00000000-0000-0000-0000-000000000000", "TestExport", null,
            com.azure.core.util.Context.NONE);
    }
}
