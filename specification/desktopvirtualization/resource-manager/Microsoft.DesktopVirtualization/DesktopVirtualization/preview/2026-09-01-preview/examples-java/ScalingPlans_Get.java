
/**
 * Samples for ScalingPlans GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlans_Get.json
     */
    /**
     * Sample code: ScalingPlans_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void
        scalingPlansGet(com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlans().getByResourceGroupWithResponse("resourceGroup1", "scalingPlan1",
            com.azure.core.util.Context.NONE);
    }
}
