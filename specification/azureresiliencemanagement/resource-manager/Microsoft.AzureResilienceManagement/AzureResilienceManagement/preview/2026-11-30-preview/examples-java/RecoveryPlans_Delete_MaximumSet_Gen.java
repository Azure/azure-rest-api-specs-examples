
/**
 * Samples for RecoveryPlans Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryPlans_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoveryPlans_Delete_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryPlansDeleteMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryPlans().delete("sampleServiceGroupName", "samplePlanName", com.azure.core.util.Context.NONE);
    }
}
