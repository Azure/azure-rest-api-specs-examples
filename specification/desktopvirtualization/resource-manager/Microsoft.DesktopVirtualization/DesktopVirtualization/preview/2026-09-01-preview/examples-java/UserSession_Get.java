
/**
 * Samples for UserSessions Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/UserSession_Get.json
     */
    /**
     * Sample code: UserSessions_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        userSessionsGet(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.userSessions().getWithResponse("resourceGroup1", "hostPool1", "sessionHost1.microsoft.com", "1",
            com.azure.core.util.Context.NONE);
    }
}
