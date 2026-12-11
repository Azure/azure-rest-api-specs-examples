
/**
 * Samples for EventsOperation List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/Events_ListBySubscriptionId.json
     */
    /**
     * Sample code: ListEventsBySubscriptionId.
     * 
     * @param manager Entry point to ResourceHealthManager.
     */
    public static void
        listEventsBySubscriptionId(com.azure.resourcemanager.resourcehealth.ResourceHealthManager manager) {
        manager.eventsOperations().list("service eq 'Virtual Machines' or region eq 'West US'", "5/12/2025",
            com.azure.core.util.Context.NONE);
    }
}
