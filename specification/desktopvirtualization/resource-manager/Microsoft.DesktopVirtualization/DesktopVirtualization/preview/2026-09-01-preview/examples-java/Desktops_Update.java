
import com.azure.resourcemanager.desktopvirtualization.models.DesktopPatch;

/**
 * Samples for Desktops Update.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/Desktops_Update.json
     */
    /**
     * Sample code: Desktops_Update.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        desktopsUpdate(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.desktops().updateWithResponse("resourceGroup1", "applicationGroup1", "SessionDesktop",
            new DesktopPatch().withDescription("des1").withFriendlyName("friendly"), com.azure.core.util.Context.NONE);
    }
}
