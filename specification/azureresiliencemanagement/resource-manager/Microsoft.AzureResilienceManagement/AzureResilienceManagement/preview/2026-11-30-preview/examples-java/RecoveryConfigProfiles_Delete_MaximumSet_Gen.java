
/**
 * Samples for RecoveryConfigProfiles Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryConfigProfiles_Delete_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoveryConfigProfiles_Delete_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryConfigProfilesDeleteMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryConfigProfiles().delete("contoso-service-group", "cyber-plan", "azure-vm-default",
            com.azure.core.util.Context.NONE);
    }
}
