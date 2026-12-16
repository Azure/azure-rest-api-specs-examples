
/**
 * Samples for GoalResources List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/GoalResources_List_MaximumSet_Gen.json
     */
    /**
     * Sample code: GoalResources_List_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void goalResourcesListMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.goalResources().list("sg1", "ga1", "xntbyoswztnmvitj", 69, com.azure.core.util.Context.NONE);
    }
}
