
/**
 * Samples for ScalingPlanPooledSchedules Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlanPooledSchedules_Delete.json
     */
    /**
     * Sample code: ScalingPlanPooledSchedules_Delete.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void scalingPlanPooledSchedulesDelete(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlanPooledSchedules().deleteWithResponse("resourceGroup1", "scalingPlan1",
            "scalingPlanScheduleWeekdays1", com.azure.core.util.Context.NONE);
    }
}
