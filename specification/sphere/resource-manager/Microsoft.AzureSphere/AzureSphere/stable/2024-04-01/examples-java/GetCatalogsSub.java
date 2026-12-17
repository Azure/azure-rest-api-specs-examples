
/**
 * Samples for Catalogs List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2024-04-01/GetCatalogsSub.json
     */
    /**
     * Sample code: Catalogs_ListBySubscription.
     * 
     * @param manager Entry point to AzureSphereManager.
     */
    public static void catalogsListBySubscription(com.azure.resourcemanager.sphere.AzureSphereManager manager) {
        manager.catalogs().list(com.azure.core.util.Context.NONE);
    }
}
