
/**
 * Samples for AvailabilityStatuses List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/AvailabilityStatuses_List.json
     */
    /**
     * Sample code: GetHealthHistoryByResource.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void
        getHealthHistoryByResource(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.availabilityStatuses().list("resourceUri", null, null, com.azure.core.util.Context.NONE);
    }
}
