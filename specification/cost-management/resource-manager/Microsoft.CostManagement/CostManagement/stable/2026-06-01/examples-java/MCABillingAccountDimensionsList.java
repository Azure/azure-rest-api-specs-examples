
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MCABillingAccountDimensionsList.json
     */
    /**
     * Sample code: BillingAccountDimensionsList-MCA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        billingAccountDimensionsListMCA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list("providers/Microsoft.Billing/billingAccounts/12345:6789", null, null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
