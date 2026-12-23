
/**
 * Samples for Budgets Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/Budgets/Get/ReservationUtilization/Get-ReservationUtilization-AlertRule.json
     */
    /**
     * Sample code: Get-ReservationUtilization-AlertRule.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void
        getReservationUtilizationAlertRule(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().getWithResponse(
            "providers/Microsoft.Billing/billingAccounts/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee:ffffffff-gggg-hhhh-iiii-jjjjjjjjjjjj_2023-04-01/billingProfiles/KKKK-LLLL-MMM-NNN",
            "TestAlertRule", com.azure.core.util.Context.NONE);
    }
}
