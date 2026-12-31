
/**
 * Samples for Components ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-01-23-preview/ComponentsListByResourceGroup.json
     */
    /**
     * Sample code: ComponentListByResourceGroup.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void
        componentListByResourceGroup(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.components().listByResourceGroup("my-resource-group", com.azure.core.util.Context.NONE);
    }
}
