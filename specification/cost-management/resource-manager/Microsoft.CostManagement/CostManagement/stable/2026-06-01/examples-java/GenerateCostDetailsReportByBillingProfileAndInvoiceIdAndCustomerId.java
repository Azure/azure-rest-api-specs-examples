
import com.azure.resourcemanager.costmanagement.models.CostDetailsMetricType;
import com.azure.resourcemanager.costmanagement.models.GenerateCostDetailsReportRequestDefinition;

/**
 * Samples for GenerateCostDetailsReport CreateOperation.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/GenerateCostDetailsReportByBillingProfileAndInvoiceIdAndCustomerId.json
     */
    /**
     * Sample code: GenerateCostDetailsReportByBillingProfileAndInvoiceIdAndCustomerId.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void generateCostDetailsReportByBillingProfileAndInvoiceIdAndCustomerId(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.generateCostDetailsReports().createOperation(
            "providers/Microsoft.Billing/billingAccounts/12345:6789/customers/13579",
            new GenerateCostDetailsReportRequestDefinition().withMetric(CostDetailsMetricType.ACTUAL_COST)
                .withInvoiceId("M1234567"),
            com.azure.core.util.Context.NONE);
    }
}
