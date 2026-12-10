
/**
 * Samples for EventOperation GetByTenantIdAndTrackingId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/Event_GetByTenantIdAndTrackingId.json
     */
    /**
     * Sample code: EventByTenantIdAndTrackingId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void
        eventByTenantIdAndTrackingId(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.eventOperations().getByTenantIdAndTrackingIdWithResponse("eventTrackingId",
            "properties/status eq 'Active'", "7/10/2022", com.azure.core.util.Context.NONE);
    }
}
