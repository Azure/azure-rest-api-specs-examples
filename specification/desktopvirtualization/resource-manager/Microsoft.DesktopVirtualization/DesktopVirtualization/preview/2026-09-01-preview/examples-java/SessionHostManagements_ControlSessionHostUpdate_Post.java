
import com.azure.resourcemanager.desktopvirtualization.models.HostPoolUpdateAction;
import com.azure.resourcemanager.desktopvirtualization.models.HostPoolUpdateControlParameter;

/**
 * Samples for ControlSessionHostUpdate Post.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/SessionHostManagements_ControlSessionHostUpdate_Post.json
     */
    /**
     * Sample code: SessionHostManagements_ControlSessionHostUpdate_Post.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void sessionHostManagementsControlSessionHostUpdatePost(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.controlSessionHostUpdates()
            .post(
                "resourceGroup1", "hostPool1", new HostPoolUpdateControlParameter()
                    .withAction(HostPoolUpdateAction.START).withCancelMessage("Host pool update started"),
                com.azure.core.util.Context.NONE);
    }
}
