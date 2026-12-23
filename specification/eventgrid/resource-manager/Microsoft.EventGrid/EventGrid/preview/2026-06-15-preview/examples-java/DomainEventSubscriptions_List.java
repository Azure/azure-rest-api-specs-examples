
/**
 * Samples for DomainEventSubscriptions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/DomainEventSubscriptions_List.json
     */
    /**
     * Sample code: DomainEventSubscriptions_List.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainEventSubscriptionsList(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domainEventSubscriptions().list("examplerg", "exampleDomain1", null, null,
            com.azure.core.util.Context.NONE);
    }
}
