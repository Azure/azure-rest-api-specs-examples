
/**
 * Samples for AggregatedCost GetByManagementGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/AggregatedCostByManagementGroupFilterByDate.json
     */
    /**
     * Sample code: AggregatedCostByManagementGroupFilterByDate.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        aggregatedCostByManagementGroupFilterByDate(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.aggregatedCosts().getByManagementGroupWithResponse("managementGroupForTest",
            "usageStart ge '2018-08-15' and properties/usageStart le '2018-08-31'", com.azure.core.util.Context.NONE);
    }
}
