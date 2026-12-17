
/**
 * Samples for SessionHosts Create.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHosts_Create.json
     */
    /**
     * Sample code: SessionHost_Create.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        sessionHostCreate(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.sessionHosts().define("sessionHost1.microsoft.com").withExistingHostPool("resourceGroup1", "hostPool1")
            .create();
    }
}
