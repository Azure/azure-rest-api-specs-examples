
/**
 * Samples for PrivateLinkResources Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01-preview/PrivateEndpointConnections/PrivateLinkResourcesGet.json
     */
    /**
     * Sample code: NameSpacePrivateLinkResourceGet.
     * 
     * @param manager Entry point to RelayManager.
     */
    public static void nameSpacePrivateLinkResourceGet(com.azure.resourcemanager.relay.RelayManager manager) {
        manager.privateLinkResources().getWithResponse("resourcegroup", "example-RelayNamespace-5849",
            "{PrivateLinkResource name}", com.azure.core.util.Context.NONE);
    }
}
