
/**
 * Samples for ProactiveDetectionConfigurations Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2015-05-01/ProactiveDetectionConfigurationGet.json
     */
    /**
     * Sample code: ProactiveDetectionConfigurationGet.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void proactiveDetectionConfigurationGet(
        com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.proactiveDetectionConfigurations().getWithResponse("my-resource-group", "my-component",
            "slowpageloadtime", com.azure.core.util.Context.NONE);
    }
}
