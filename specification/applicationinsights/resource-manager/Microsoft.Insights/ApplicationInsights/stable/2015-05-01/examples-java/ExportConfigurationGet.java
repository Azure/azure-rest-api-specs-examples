
/**
 * Samples for ExportConfigurations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2015-05-01/ExportConfigurationGet.json
     */
    /**
     * Sample code: ExportConfigurationGet.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void
        exportConfigurationGet(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.exportConfigurations().getWithResponse("my-resource-group", "my-component",
            "uGOoki0jQsyEs3IdQ83Q4QsNr4=", com.azure.core.util.Context.NONE);
    }
}
