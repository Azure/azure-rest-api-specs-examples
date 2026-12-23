
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/MCAInvoiceSectionDimensionsListExpandAndTop.json
     */
    /**
     * Sample code: InvoiceSectionDimensionsListExpandAndTop-MCA.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void invoiceSectionDimensionsListExpandAndTopMCA(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list(
            "providers/Microsoft.Billing/billingAccounts/12345:6789/billingProfiles/13579/invoiceSections/9876", null,
            "properties/data", null, 5, com.azure.core.util.Context.NONE);
    }
}
