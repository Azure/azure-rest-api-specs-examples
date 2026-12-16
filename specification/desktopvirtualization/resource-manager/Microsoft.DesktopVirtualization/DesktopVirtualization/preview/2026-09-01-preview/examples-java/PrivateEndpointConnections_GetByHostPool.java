
/**
 * Samples for PrivateEndpointConnections GetByHostPool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/PrivateEndpointConnections_GetByHostPool.json
     */
    /**
     * Sample code: PrivateEndpointConnections_GetByHostPool.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void privateEndpointConnectionsGetByHostPool(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.privateEndpointConnections().getByHostPoolWithResponse("resourceGroup1", "hostPool1",
            "hostPool1.377103f1-5179-4bdf-8556-4cdd3207cc5b", com.azure.core.util.Context.NONE);
    }
}
