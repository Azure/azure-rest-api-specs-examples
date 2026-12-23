
import com.azure.resourcemanager.costmanagement.models.CheckNameAvailabilityRequest;

/**
 * Samples for ScheduledActions CheckNameAvailability.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/scheduledActions/checkNameAvailability-private-scheduledAction.json
     */
    /**
     * Sample code: ScheduledActionCheckNameAvailability.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        scheduledActionCheckNameAvailability(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.scheduledActions().checkNameAvailabilityWithResponse(new CheckNameAvailabilityRequest()
            .withName("testName").withType("Microsoft.CostManagement/ScheduledActions"),
            com.azure.core.util.Context.NONE);
    }
}
