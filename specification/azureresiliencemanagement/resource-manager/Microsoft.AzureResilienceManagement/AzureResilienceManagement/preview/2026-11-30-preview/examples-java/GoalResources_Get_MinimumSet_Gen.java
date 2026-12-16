
/**
 * Samples for GoalResources Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/GoalResources_Get_MinimumSet_Gen.json
     */
    /**
     * Sample code: GoalResources_Get_MinimumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void
        goalResourcesGetMinimumSet(com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.goalResources().getWithResponse("sg1", "ga1", "gr1", com.azure.core.util.Context.NONE);
    }
}
