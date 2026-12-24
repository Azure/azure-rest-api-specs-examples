
import com.azure.resourcemanager.costmanagement.models.GenerateDetailedCostReportDefinition;
import com.azure.resourcemanager.costmanagement.models.GenerateDetailedCostReportMetricType;

/**
 * Samples for GenerateDetailedCostReport CreateOperation.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/GenerateDetailedCostReportByBillingProfileAndInvoiceIdAndCustomerId.json
     */
    /**
     * Sample code: GenerateDetailedCostReportByBillingProfileAndInvoiceIdAndCustomerId.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void generateDetailedCostReportByBillingProfileAndInvoiceIdAndCustomerId(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.generateDetailedCostReports().createOperation(
            "providers/Microsoft.Billing/billingAccounts/12345:6789/billingProfiles/13579",
            new GenerateDetailedCostReportDefinition().withMetric(GenerateDetailedCostReportMetricType.ACTUAL_COST)
                .withInvoiceId("M1234567").withCustomerId("456789"),
            com.azure.core.util.Context.NONE);
    }
}
