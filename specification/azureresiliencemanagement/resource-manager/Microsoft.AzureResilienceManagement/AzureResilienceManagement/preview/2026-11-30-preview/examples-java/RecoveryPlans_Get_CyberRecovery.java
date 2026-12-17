
/**
 * Samples for RecoveryPlans Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryPlans_Get_CyberRecovery.json
     */
    /**
     * Sample code: RecoveryPlans_Get_CyberRecovery.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryPlansGetCyberRecovery(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryPlans().getWithResponse("contoso-service-group", "cyber-plan",
            com.azure.core.util.Context.NONE);
    }
}
