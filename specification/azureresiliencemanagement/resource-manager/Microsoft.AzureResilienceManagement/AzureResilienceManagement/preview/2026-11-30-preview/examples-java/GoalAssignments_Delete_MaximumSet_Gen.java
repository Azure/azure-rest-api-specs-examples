
/**
 * Samples for GoalAssignments Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/GoalAssignments_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: GoalAssignments_Delete_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void goalAssignmentsDeleteMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.goalAssignments().delete("sg1", "ga1", com.azure.core.util.Context.NONE);
    }
}
