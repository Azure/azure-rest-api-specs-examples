
/**
 * Samples for UpgradableVersions Details.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-03-15-preview/UpgradableVersions_Details.json
     */
    /**
     * Sample code: UpgradableVersions_Details.
     * 
     * @param manager Entry point to ElasticManager.
     */
    public static void upgradableVersionsDetails(com.azure.resourcemanager.elastic.ElasticManager manager) {
        manager.upgradableVersions().detailsWithResponse("myResourceGroup", "myMonitor",
            com.azure.core.util.Context.NONE);
    }
}
