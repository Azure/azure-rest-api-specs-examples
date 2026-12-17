
/**
 * Samples for ScalingPlanPooledSchedules List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlanPooledSchedules_List.json
     */
    /**
     * Sample code: ScalingPlanPooledSchedules_List.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void scalingPlanPooledSchedulesList(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlanPooledSchedules().list("resourceGroup1", "scalingPlan1", 10, true, 0,
            com.azure.core.util.Context.NONE);
    }
}
