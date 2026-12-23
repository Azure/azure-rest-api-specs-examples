
/**
 * Samples for ScheduledActions RunByScope.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/scheduledAction-sendNow-shared.json
     */
    /**
     * Sample code: ScheduledActionRunByScope.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        scheduledActionRunByScope(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().runByScopeWithResponse("subscriptions/00000000-0000-0000-0000-000000000000",
            "monthlyCostByResource", com.azure.core.util.Context.NONE);
    }
}
