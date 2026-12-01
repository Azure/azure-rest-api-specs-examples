
/**
 * Samples for AggregatedCost GetForBillingPeriodByManagementGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/AggregatedCostForBillingPeriodByManagementGroup.json
     */
    /**
     * Sample code: AggregatedCostListForBillingPeriodByManagementGroup.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void aggregatedCostListForBillingPeriodByManagementGroup(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.aggregatedCosts().getForBillingPeriodByManagementGroupWithResponse("managementGroupForTest", "201807",
            com.azure.core.util.Context.NONE);
    }
}
