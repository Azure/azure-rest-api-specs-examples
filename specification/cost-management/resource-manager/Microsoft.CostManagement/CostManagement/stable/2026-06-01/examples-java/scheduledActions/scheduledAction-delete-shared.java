
/**
 * Samples for ScheduledActions DeleteByScope.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/scheduledAction-delete-shared.json
     */
    /**
     * Sample code: ScheduledActionDeleteByScope.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        scheduledActionDeleteByScope(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().deleteByScopeWithResponse("subscriptions/00000000-0000-0000-0000-000000000000",
            "monthlyCostByResource", com.azure.core.util.Context.NONE);
    }
}
