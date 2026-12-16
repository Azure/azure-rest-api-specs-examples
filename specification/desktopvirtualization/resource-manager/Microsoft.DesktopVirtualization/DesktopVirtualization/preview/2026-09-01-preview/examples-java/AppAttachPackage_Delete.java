
/**
 * Samples for AppAttachPackage Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/AppAttachPackage_Delete.json
     */
    /**
     * Sample code: AppAttachPackage_Delete.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        appAttachPackageDelete(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.appAttachPackages().deleteWithResponse("resourceGroup1", "packagefullname", null,
            com.azure.core.util.Context.NONE);
    }
}
