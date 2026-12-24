
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/BillingAccountDimensionsListExpandAndTop.json
     */
    /**
     * Sample code: BillingAccountDimensionsListExpandAndTop-Legacy.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void billingAccountDimensionsListExpandAndTopLegacy(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list("providers/Microsoft.Billing/billingAccounts/100", null, "properties/data", null, 5,
            com.azure.core.util.Context.NONE);
    }
}
