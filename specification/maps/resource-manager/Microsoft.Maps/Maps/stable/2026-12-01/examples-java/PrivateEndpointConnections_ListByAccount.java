
/**
 * Samples for PrivateEndpointConnections ListByAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/PrivateEndpointConnections_ListByAccount.json
     */
    /**
     * Sample code: PrivateEndpointConnections_ListByAccount.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void
        privateEndpointConnectionsListByAccount(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.privateEndpointConnections().listByAccount("myResourceGroup", "myMapsAccount",
            com.azure.core.util.Context.NONE);
    }
}
