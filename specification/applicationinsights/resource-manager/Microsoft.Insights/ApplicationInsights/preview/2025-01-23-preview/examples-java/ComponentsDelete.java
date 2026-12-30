
/**
 * Samples for Components Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-01-23-preview/ComponentsDelete.json
     */
    /**
     * Sample code: ComponentsDelete.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void
        componentsDelete(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.components().deleteByResourceGroupWithResponse("my-resource-group", "my-component",
            com.azure.core.util.Context.NONE);
    }
}
