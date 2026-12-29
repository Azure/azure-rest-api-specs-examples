
/**
 * Samples for PrivateLinkResources Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/PrivateLinkResources_Get.json
     */
    /**
     * Sample code: Get a private link resource.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void getAPrivateLinkResource(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.privateLinkResources().getWithResponse("myResourceGroup", "myMapsAccount", "mapsAccount",
            com.azure.core.util.Context.NONE);
    }
}
