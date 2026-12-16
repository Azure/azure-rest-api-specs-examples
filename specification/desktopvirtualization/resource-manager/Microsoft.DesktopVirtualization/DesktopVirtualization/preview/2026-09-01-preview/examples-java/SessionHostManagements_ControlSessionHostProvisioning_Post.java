
import com.azure.resourcemanager.desktopvirtualization.models.HostPoolProvisioningAction;
import com.azure.resourcemanager.desktopvirtualization.models.HostPoolProvisioningControlParameter;

/**
 * Samples for ControlSessionHostProvisioning Post.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostManagements_ControlSessionHostProvisioning_Post.json
     */
    /**
     * Sample code: SessionHostManagements_ControlSessionHostProvisioning_Post.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostManagementsControlSessionHostProvisioningPost(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.controlSessionHostProvisionings().post(
            "resourceGroup1", "hostPool1", new HostPoolProvisioningControlParameter()
                .withAction(HostPoolProvisioningAction.CANCEL).withCancelMessage("Cancel host pool provisioning"),
            com.azure.core.util.Context.NONE);
    }
}
