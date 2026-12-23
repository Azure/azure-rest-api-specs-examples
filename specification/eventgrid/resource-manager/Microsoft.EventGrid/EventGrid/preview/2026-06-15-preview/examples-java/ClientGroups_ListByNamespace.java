
/**
 * Samples for ClientGroups ListByNamespace.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/ClientGroups_ListByNamespace.json
     */
    /**
     * Sample code: ClientGroups_ListByNamespace.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void clientGroupsListByNamespace(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.clientGroups().listByNamespace("examplerg", "namespace123", null, null,
            com.azure.core.util.Context.NONE);
    }
}
