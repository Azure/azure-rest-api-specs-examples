
/**
 * Samples for NetworkSecurityPerimeters GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/NetworkSecurityPerimeterGetGeoLinked.json
     */
    /**
     * Sample code: Get a geo-linked Network Security Perimeter.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void getAGeoLinkedNetworkSecurityPerimeter(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getNetworkSecurityPerimeters().getByResourceGroupWithResponse("rg1", "nsp2",
            com.azure.core.util.Context.NONE);
    }
}
