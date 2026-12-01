
/**
 * Samples for UsageDetails List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/UsageDetailsListByManagementGroup.json
     */
    /**
     * Sample code: ManagementGroupUsageDetailsList-Legacy.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        managementGroupUsageDetailsListLegacy(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.usageDetails().list("subscriptions/00000000-0000-0000-0000-000000000000", null, null, null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
