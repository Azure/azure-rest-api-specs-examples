
/**
 * Samples for DrillResources List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/DrillResources_List_Regional.json
     */
    /**
     * Sample code: DrillResources_List_Regional.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void
        drillResourcesListRegional(com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.drillResources().list("sampleServiceGroupName", "regionalDrill", null, null,
            com.azure.core.util.Context.NONE);
    }
}
