
/**
 * Samples for ScalingPlans List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-09-01-preview/ScalingPlans_ListBySubscription.json
     */
    /**
     * Sample code: ScalingPlans_ListBySubscription.
     * 
     * @param manager Entry point to DesktopVirtualizationManager.
     */
    public static void scalingPlansListBySubscription(
        com.azure.resourcemanager.desktopvirtualization.DesktopVirtualizationManager manager) {
        manager.scalingPlans().list(10, true, 0, com.azure.core.util.Context.NONE);
    }
}
