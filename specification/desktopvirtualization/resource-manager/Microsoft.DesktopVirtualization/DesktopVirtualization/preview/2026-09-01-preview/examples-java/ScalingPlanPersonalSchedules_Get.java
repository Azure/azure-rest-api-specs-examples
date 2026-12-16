
/**
 * Samples for ScalingPlanPersonalSchedules Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlanPersonalSchedules_Get.json
     */
    /**
     * Sample code: ScalingPlanPersonalSchedules_Get.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void scalingPlanPersonalSchedulesGet(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlanPersonalSchedules().getWithResponse("resourceGroup1", "PersonalScalingPlan1",
            "PersonalScalingPlanSchedule", com.azure.core.util.Context.NONE);
    }
}
