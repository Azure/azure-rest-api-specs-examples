
/**
 * Samples for Components GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-01-23-preview/ComponentsGetWithoutOtlp.json
     */
    /**
     * Sample code: ComponentGetWithoutOtlp.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void
        componentGetWithoutOtlp(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.components().getByResourceGroupWithResponse("my-resource-group", "my-component",
            com.azure.core.util.Context.NONE);
    }
}
