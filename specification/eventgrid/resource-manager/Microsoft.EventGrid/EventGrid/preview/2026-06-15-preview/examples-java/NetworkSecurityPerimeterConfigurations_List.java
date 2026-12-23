
import com.azure.resourcemanager.eventgrid.models.NetworkSecurityPerimeterResourceType;

/**
 * Samples for NetworkSecurityPerimeterConfigurations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/NetworkSecurityPerimeterConfigurations_List.json
     */
    /**
     * Sample code: NetworkSecurityPerimeterConfigurations_List.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        networkSecurityPerimeterConfigurationsList(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.networkSecurityPerimeterConfigurations().list("examplerg", NetworkSecurityPerimeterResourceType.TOPICS,
            "exampleResourceName", com.azure.core.util.Context.NONE);
    }
}
