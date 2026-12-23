
/**
 * Samples for NamespaceTopics Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/NamespaceTopics_Get.json
     */
    /**
     * Sample code: NamespaceTopics_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void namespaceTopicsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.namespaceTopics().getWithResponse("examplerg", "examplenamespace2", "examplenamespacetopic2",
            com.azure.core.util.Context.NONE);
    }
}
