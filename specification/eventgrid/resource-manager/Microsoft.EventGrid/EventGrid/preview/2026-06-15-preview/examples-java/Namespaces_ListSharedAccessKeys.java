
/**
 * Samples for Namespaces ListSharedAccessKeys.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Namespaces_ListSharedAccessKeys.json
     */
    /**
     * Sample code: Namespaces_ListSharedAccessKeys.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void namespacesListSharedAccessKeys(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.namespaces().listSharedAccessKeysWithResponse("examplerg", "exampleNamespaceName1",
            com.azure.core.util.Context.NONE);
    }
}
