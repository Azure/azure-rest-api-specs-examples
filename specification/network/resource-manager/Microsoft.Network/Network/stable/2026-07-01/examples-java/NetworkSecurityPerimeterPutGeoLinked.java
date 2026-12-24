
import com.azure.resourcemanager.network.fluent.models.NetworkSecurityPerimeterInner;
import com.azure.resourcemanager.network.models.NspCreateMode;

/**
 * Samples for NetworkSecurityPerimeters CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-07-01/NetworkSecurityPerimeterPutGeoLinked.json
     */
    /**
     * Sample code: Create a geo-linked Network Security Perimeter.
     * 
     * @param manager Entry point to NetworkManager.
     */
    public static void
        createAGeoLinkedNetworkSecurityPerimeter(com.azure.resourcemanager.network.NetworkManager manager) {
        manager.serviceClient().getNetworkSecurityPerimeters().createOrUpdate("rg1", "nsp2",
            new NetworkSecurityPerimeterInner().withLocation("westus2")
                .withCreateMode(NspCreateMode.GEO_LINKED_PERIMETER).withRemotePerimeterId(
                    "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/rg1/providers/Microsoft.Network/networkSecurityPerimeters/nsp1"),
            com.azure.core.util.Context.NONE);
    }
}
