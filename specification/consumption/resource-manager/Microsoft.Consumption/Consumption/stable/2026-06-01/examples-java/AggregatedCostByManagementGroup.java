
/**
 * Samples for AggregatedCost GetByManagementGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/AggregatedCostByManagementGroup.json
     */
    /**
     * Sample code: AggregatedCostByManagementGroup.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        aggregatedCostByManagementGroup(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.aggregatedCosts().getByManagementGroupWithResponse("managementGroupForTest", null,
            com.azure.core.util.Context.NONE);
    }
}
