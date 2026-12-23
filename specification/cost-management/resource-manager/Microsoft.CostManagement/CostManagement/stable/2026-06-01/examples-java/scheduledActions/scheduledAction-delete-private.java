
/**
 * Samples for ScheduledActions Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/scheduledAction-delete-private.json
     */
    /**
     * Sample code: PrivateScheduledActionDelete.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        privateScheduledActionDelete(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().deleteWithResponse("monthlyCostByResource", com.azure.core.util.Context.NONE);
    }
}
