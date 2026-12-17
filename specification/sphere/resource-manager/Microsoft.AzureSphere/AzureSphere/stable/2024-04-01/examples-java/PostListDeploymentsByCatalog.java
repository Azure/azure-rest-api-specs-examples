
/**
 * Samples for Catalogs ListDeployments.
 */
public final class Main {
    /*
     * x-ms-original-file: 2024-04-01/PostListDeploymentsByCatalog.json
     */
    /**
     * Sample code: Catalogs_ListDeployments.
     * 
     * @param manager Entry point to AzureSphereManager.
     */
    public static void catalogsListDeployments(com.azure.resourcemanager.sphere.AzureSphereManager manager) {
        manager.catalogs().listDeployments("MyResourceGroup1", "MyCatalog1", null, null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
