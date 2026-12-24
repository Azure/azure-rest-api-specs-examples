
/**
 * Samples for CostAllocationRules Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/CostAllocationRuleGet.json
     */
    /**
     * Sample code: CostAllocationRules.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void costAllocationRules(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.costAllocationRules().getWithResponse("100", "testRule", com.azure.core.util.Context.NONE);
    }
}
