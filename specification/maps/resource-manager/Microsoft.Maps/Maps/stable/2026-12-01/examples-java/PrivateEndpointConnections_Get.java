
/**
 * Samples for PrivateEndpointConnections Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/PrivateEndpointConnections_Get.json
     */
    /**
     * Sample code: PrivateEndpointConnections_Get.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void privateEndpointConnectionsGet(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.privateEndpointConnections().getWithResponse("myResourceGroup", "myMapsAccount",
            "privateEndpointConnectionName", com.azure.core.util.Context.NONE);
    }
}
