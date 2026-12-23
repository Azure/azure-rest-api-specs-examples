
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MCAInvoiceSectionDimensionsList.json
     */
    /**
     * Sample code: InvoiceSectionDimensionsList-MCA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        invoiceSectionDimensionsListMCA(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list(
            "providers/Microsoft.Billing/billingAccounts/12345:6789/billingProfiles/13579/invoiceSections/9876", null,
            null, null, null, com.azure.core.util.Context.NONE);
    }
}
