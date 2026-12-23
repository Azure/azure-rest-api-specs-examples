
/**
 * Samples for Dimensions List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/EnrollmentAccountDimensionsList.json
     */
    /**
     * Sample code: EnrollmentAccountDimensionsList-Legacy.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        enrollmentAccountDimensionsListLegacy(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.dimensions().list("providers/Microsoft.Billing/billingAccounts/100/enrollmentAccounts/456", null, null,
            null, null, com.azure.core.util.Context.NONE);
    }
}
