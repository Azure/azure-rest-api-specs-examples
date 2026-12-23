
/**
 * Samples for Domains GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/Domains_Get.json
     */
    /**
     * Sample code: Domains_Get.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void domainsGet(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.domains().getByResourceGroupWithResponse("examplerg", "exampledomain2",
            com.azure.core.util.Context.NONE);
    }
}
