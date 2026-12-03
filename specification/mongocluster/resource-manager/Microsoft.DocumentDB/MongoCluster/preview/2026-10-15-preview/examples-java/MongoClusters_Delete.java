
/**
 * Samples for MongoClusters Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-15-preview/MongoClusters_Delete.json
     */
    /**
     * Sample code: Deletes a DocumentDB cluster resource.
     * 
     * @param manager Entry point to MongoClusterManager.
     */
    public static void
        deletesADocumentDBClusterResource(com.azure.resourcemanager.mongocluster.MongoClusterManager manager) {
        manager.mongoClusters().delete("TestResourceGroup", "myMongoCluster", com.azure.core.util.Context.NONE);
    }
}
