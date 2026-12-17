
/**
 * Samples for RecoveryConfigProfiles Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryConfigProfiles_Get_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoveryConfigProfiles_Get_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryConfigProfilesGetMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryConfigProfiles().getWithResponse("contoso-service-group", "cyber-plan", "azure-vm-default",
            com.azure.core.util.Context.NONE);
    }
}
