
/**
 * Samples for HostPools RetrieveRegistrationToken.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/HostPools_RetrieveRegistrationToken.json
     */
    /**
     * Sample code: HostPools_RetrieveRegistrationToken.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void hostPoolsRetrieveRegistrationToken(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.hostPools().retrieveRegistrationTokenWithResponse("resourceGroup1", "hostPool1",
            com.azure.core.util.Context.NONE);
    }
}
