
/**
 * Samples for UsageDetails List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/UsageDetailsListByEnrollmentAccount.json
     */
    /**
     * Sample code: EnrollmentAccountUsageDetailsList-Legacy.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        enrollmentAccountUsageDetailsListLegacy(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.usageDetails().list("providers/Microsoft.Billing/EnrollmentAccounts/1234", null, null, null, null, null,
            com.azure.core.util.Context.NONE);
    }
}
