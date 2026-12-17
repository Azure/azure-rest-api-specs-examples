
/**
 * Samples for Catalogs CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2024-04-01/PutCatalog.json
     */
    /**
     * Sample code: Catalogs_CreateOrUpdate.
     * 
     * @param manager Entry point to AzureSphereManager.
     */
    public static void catalogsCreateOrUpdate(com.azure.resourcemanager.sphere.AzureSphereManager manager) {
        manager.catalogs().define("MyCatalog1").withRegion("global").withExistingResourceGroup("MyResourceGroup1")
            .create();
    }
}
