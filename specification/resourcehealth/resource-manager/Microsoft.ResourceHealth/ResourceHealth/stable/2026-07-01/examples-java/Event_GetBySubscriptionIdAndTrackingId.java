
/**
 * Samples for EventOperation GetBySubscriptionIdAndTrackingId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/Event_GetBySubscriptionIdAndTrackingId.json
     */
    /**
     * Sample code: GetRetirementEventBySubscriptionIdAndTrackingId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void getRetirementEventBySubscriptionIdAndTrackingId(
        com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.eventOperations().getBySubscriptionIdAndTrackingIdWithResponse("eventTrackingId",
            "properties/status eq 'Active'", "5/12/2025", com.azure.core.util.Context.NONE);
    }
}
