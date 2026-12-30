
import com.azure.resourcemanager.applicationinsights.models.CategoryType;

/**
 * Samples for Workbooks ListByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2023-06-01/WorkbooksManagedList.json
     */
    /**
     * Sample code: WorkbooksManagedList.
     * 
     * @param manager Entry point to ApplicationInsightsManager.
     */
    public static void
        workbooksManagedList(com.azure.resourcemanager.applicationinsights.ApplicationInsightsManager manager) {
        manager.workbooks().listByResourceGroup("my-resource-group", CategoryType.WORKBOOK, null,
            "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/my-resource-group/providers/Microsoft.Web/sites/MyApp",
            null, com.azure.core.util.Context.NONE);
    }
}
