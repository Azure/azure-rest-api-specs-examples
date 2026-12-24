
/**
 * Samples for ScheduledActions Run.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/scheduledAction-sendNow-private.json
     */
    /**
     * Sample code: ScheduledActionSendNow.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void scheduledActionSendNow(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().runWithResponse("monthlyCostByResource", com.azure.core.util.Context.NONE);
    }
}
