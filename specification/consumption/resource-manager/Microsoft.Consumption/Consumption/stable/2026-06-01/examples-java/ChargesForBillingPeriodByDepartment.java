
/**
 * Samples for Charges List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ChargesForBillingPeriodByDepartment.json
     */
    /**
     * Sample code: ChangesForBillingPeriodByDepartment-Legacy.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void
        changesForBillingPeriodByDepartmentLegacy(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.charges().listWithResponse("providers/Microsoft.Billing/BillingAccounts/1234/departments/42425", null,
            null, null, null, com.azure.core.util.Context.NONE);
    }
}
