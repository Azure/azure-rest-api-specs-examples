
/**
 * Samples for MsixPackages List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/MSIXPackages_List.json
     */
    /**
     * Sample code: MSIXPackages_List.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        mSIXPackagesList(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.msixPackages().list("resourceGroup1", "hostpool1", 10, true, 0, com.azure.core.util.Context.NONE);
    }
}
