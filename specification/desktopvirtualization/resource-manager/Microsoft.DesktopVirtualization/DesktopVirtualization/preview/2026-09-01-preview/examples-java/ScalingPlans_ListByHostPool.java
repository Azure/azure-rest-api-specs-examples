
/**
 * Samples for ScalingPlans ListByHostPool.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlans_ListByHostPool.json
     */
    /**
     * Sample code: ScalingPlans_ListByHostPool.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void scalingPlansListByHostPool(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlans().listByHostPool("resourceGroup1", "hostPool1", 10, true, 0,
            com.azure.core.util.Context.NONE);
    }
}
