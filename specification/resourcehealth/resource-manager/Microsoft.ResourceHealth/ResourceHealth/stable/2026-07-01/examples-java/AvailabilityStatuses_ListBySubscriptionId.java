
/**
 * Samples for AvailabilityStatuses ListBySubscriptionId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/AvailabilityStatuses_ListBySubscriptionId.json
     */
    /**
     * Sample code: ListHealthBySubscriptionId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void
        listHealthBySubscriptionId(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.availabilityStatuses().listBySubscriptionId(null, "recommendedactions",
            com.azure.core.util.Context.NONE);
    }
}
