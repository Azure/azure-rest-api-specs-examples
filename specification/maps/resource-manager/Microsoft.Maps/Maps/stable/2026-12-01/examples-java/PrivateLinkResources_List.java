
/**
 * Samples for PrivateLinkResources ListByAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/PrivateLinkResources_List.json
     */
    /**
     * Sample code: PrivateLinkResources_List.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void privateLinkResourcesList(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.privateLinkResources().listByAccount("myResourceGroup", "myMapsAccount",
            com.azure.core.util.Context.NONE);
    }
}
