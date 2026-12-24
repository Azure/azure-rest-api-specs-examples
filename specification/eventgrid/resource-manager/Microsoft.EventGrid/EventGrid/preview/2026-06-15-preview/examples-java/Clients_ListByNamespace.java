
/**
 * Samples for Clients ListByNamespace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Clients_ListByNamespace.json
     */
    /**
     * Sample code: Clients_ListByNamespace.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void clientsListByNamespace(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.clients().listByNamespace("examplerg", "namespace123", null, null, com.azure.core.util.Context.NONE);
    }
}
