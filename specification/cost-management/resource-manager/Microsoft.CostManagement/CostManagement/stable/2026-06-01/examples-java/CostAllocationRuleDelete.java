
/**
 * Samples for CostAllocationRules Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/CostAllocationRuleDelete.json
     */
    /**
     * Sample code: DeleteCostAllocationRule.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        deleteCostAllocationRule(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.costAllocationRules().deleteByResourceGroupWithResponse("100", "testRule",
            com.azure.core.util.Context.NONE);
    }
}
