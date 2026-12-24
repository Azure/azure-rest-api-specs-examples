
/**
 * Samples for ScheduledActions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/scheduledActions-list-private.json
     */
    /**
     * Sample code: PrivateScheduledActionsList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        privateScheduledActionsList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().list(null, com.azure.core.util.Context.NONE);
    }
}
