
/**
 * Samples for GoalAssignments Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/GoalAssignments_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: GoalAssignments_Get_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void goalAssignmentsGetMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.goalAssignments().getWithResponse("sg1", "ga1", com.azure.core.util.Context.NONE);
    }
}
