
/**
 * Samples for ClientGroups CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/ClientGroups_CreateOrUpdate.json
     */
    /**
     * Sample code: ClientGroups_CreateOrUpdate.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void clientGroupsCreateOrUpdate(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.clientGroups().define("exampleClientGroupName1")
            .withExistingNamespace("examplerg", "exampleNamespaceName1").withDescription("This is a test client group")
            .withQuery("attributes.b IN ['a', 'b', 'c']").create();
    }
}
