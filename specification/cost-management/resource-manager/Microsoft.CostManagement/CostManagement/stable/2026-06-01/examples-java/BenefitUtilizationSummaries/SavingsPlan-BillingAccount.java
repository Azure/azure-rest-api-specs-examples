
/**
 * Samples for BenefitUtilizationSummaries ListByBillingAccountId.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/BenefitUtilizationSummaries/SavingsPlan-BillingAccount.json
     */
    /**
     * Sample code: SavingsPlanUtilizationSummaries-BillingAccount.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void savingsPlanUtilizationSummariesBillingAccount(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.benefitUtilizationSummaries().listByBillingAccountId("12345", null,
            "properties/usageDate ge 2022-10-15 and properties/usageDate le 2022-10-18",
            com.azure.core.util.Context.NONE);
    }
}
