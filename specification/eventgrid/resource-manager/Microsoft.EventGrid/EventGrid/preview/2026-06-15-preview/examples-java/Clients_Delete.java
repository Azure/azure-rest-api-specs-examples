
/**
 * Samples for Clients Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Clients_Delete.json
     */
    /**
     * Sample code: Clients_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void clientsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.clients().delete("examplerg", "exampleNamespaceName1", "exampleClientName1",
            com.azure.core.util.Context.NONE);
    }
}
