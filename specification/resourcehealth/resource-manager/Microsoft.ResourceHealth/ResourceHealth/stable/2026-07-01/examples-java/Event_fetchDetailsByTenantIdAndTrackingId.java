
/**
 * Samples for EventOperation FetchDetailsByTenantIdAndTrackingId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/Event_fetchDetailsByTenantIdAndTrackingId.json
     */
    /**
     * Sample code: EventDetailsByTenantIdAndTrackingId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void
        eventDetailsByTenantIdAndTrackingId(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.eventOperations().fetchDetailsByTenantIdAndTrackingIdWithResponse("eventTrackingId",
            com.azure.core.util.Context.NONE);
    }
}
