
/**
 * Samples for ScalingPlans Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlans_Delete.json
     */
    /**
     * Sample code: ScalingPlans_Delete.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        scalingPlansDelete(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlans().deleteByResourceGroupWithResponse("resourceGroup1", "scalingPlan1",
            com.azure.core.util.Context.NONE);
    }
}
