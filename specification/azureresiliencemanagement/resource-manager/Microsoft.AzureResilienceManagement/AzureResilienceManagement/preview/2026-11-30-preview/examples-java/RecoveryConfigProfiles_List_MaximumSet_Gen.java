
/**
 * Samples for RecoveryConfigProfiles List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/RecoveryConfigProfiles_List_MaximumSet_Gen.json
     */
    /**
     * Sample code: RecoveryConfigProfiles_List_MaximumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void recoveryConfigProfilesListMaximumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.recoveryConfigProfiles().list("contoso-service-group", "cyber-plan", com.azure.core.util.Context.NONE);
    }
}
