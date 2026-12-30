
/**
 * Samples for WorkItemConfigurations GetDefault.
 */
public final class Main {
    /*
     * x-ms-original-file: 2015-05-01/WorkItemConfigDefaultGet.json
     */
    /**
     * Sample code: WorkItemConfigurationsGetDefault.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void workItemConfigurationsGetDefault(
        com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.workItemConfigurations().getDefaultWithResponse("my-resource-group", "my-component",
            com.azure.core.util.Context.NONE);
    }
}
