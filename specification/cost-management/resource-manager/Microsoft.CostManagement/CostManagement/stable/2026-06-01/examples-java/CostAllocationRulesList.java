
/**
 * Samples for CostAllocationRules List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/CostAllocationRulesList.json
     */
    /**
     * Sample code: CostAllocationRulesList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void costAllocationRulesList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.costAllocationRules().list("100", com.azure.core.util.Context.NONE);
    }
}
