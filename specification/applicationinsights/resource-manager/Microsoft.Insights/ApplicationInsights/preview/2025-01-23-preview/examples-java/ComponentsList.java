
/**
 * Samples for Components List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-01-23-preview/ComponentsList.json
     */
    /**
     * Sample code: ComponentsList.json.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void
        componentsListJson(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.components().list(com.azure.core.util.Context.NONE);
    }
}
