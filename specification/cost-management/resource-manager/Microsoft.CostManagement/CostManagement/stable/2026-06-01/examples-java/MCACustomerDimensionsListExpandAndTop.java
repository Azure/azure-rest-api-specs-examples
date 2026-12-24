
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MCACustomerDimensionsListExpandAndTop.json
     */
    /**
     * Sample code: CustomerDimensionsListExpandAndTop-MCA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        customerDimensionsListExpandAndTopMCA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list("providers/Microsoft.Billing/billingAccounts/12345:6789/customers/5678", null,
            "properties/data", null, 5, com.azure.core.util.Context.NONE);
    }
}
