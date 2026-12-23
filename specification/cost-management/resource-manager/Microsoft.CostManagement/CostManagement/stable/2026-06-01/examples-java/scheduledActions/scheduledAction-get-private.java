
/**
 * Samples for ScheduledActions Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/scheduledAction-get-private.json
     */
    /**
     * Sample code: PrivateScheduledAction.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void privateScheduledAction(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().getWithResponse("monthlyCostByResource", com.azure.core.util.Context.NONE);
    }
}
