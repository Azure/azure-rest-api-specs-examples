
/**
 * Samples for DrillResources Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/DrillResources_Get_Regional.json
     */
    /**
     * Sample code: DrillResources_Get_Regional.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void
        drillResourcesGetRegional(com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.drillResources().getWithResponse("sampleServiceGroupName", "regionalDrill",
            "b6378181-9dc0-4a43-8e09-97a8b08aabaa", com.azure.core.util.Context.NONE);
    }
}
