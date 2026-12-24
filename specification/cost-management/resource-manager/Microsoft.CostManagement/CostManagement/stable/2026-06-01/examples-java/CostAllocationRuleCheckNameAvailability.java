
import com.azure.resourcemanager.costmanagement.models.CostAllocationRuleCheckNameAvailabilityRequest;

/**
 * Samples for CostAllocationRules CheckNameAvailability.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/CostAllocationRuleCheckNameAvailability.json
     */
    /**
     * Sample code: CostAllocationRuleCheckNameAvailability.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void costAllocationRuleCheckNameAvailability(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.costAllocationRules()
            .checkNameAvailabilityWithResponse("100", new CostAllocationRuleCheckNameAvailabilityRequest()
                .withName("testRule").withType("Microsoft.CostManagement/costAllocationRules"),
                com.azure.core.util.Context.NONE);
    }
}
