
/**
 * Samples for MsixPackages Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/MSIXPackages_Delete.json
     */
    /**
     * Sample code: MSIXPackages_Delete.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        mSIXPackagesDelete(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.msixPackages().deleteWithResponse("resourceGroup1", "hostpool1", "packagefullname",
            com.azure.core.util.Context.NONE);
    }
}
