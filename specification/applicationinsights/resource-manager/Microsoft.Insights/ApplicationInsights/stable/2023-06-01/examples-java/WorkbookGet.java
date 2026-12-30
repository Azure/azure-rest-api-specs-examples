
/**
 * Samples for Workbooks GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2023-06-01/WorkbookGet.json
     */
    /**
     * Sample code: WorkbookGet.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void workbookGet(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.workbooks().getByResourceGroupWithResponse("my-resource-group", "deadb33f-5e0d-4064-8ebb-1a4ed0313eb2",
            null, com.azure.core.util.Context.NONE);
    }
}
