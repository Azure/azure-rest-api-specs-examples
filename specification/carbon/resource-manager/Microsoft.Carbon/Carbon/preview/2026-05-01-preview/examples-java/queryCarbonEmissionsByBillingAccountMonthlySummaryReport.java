
import com.azure.resourcemanager.carbonoptimization.models.BillingAccountMonthlySummaryReportQueryFilter;
import com.azure.resourcemanager.carbonoptimization.models.DateRange;
import com.azure.resourcemanager.carbonoptimization.models.EmissionScopeEnum;
import java.time.LocalDate;
import java.util.Arrays;

/**
 * Samples for CarbonService QueryCarbonEmissionReportsByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-05-01-preview/queryCarbonEmissionsByBillingAccountMonthlySummaryReport.json
     */
    /**
     * Sample code: QueryCarbonEmission By BillingAccount Monthly Summary Report.
     * 
     * @param manager Entry point to CarbonOptimizationManager.
     */
    public static void queryCarbonEmissionByBillingAccountMonthlySummaryReport(
        com.azure.resourcemanager.carbonoptimization.CarbonOptimizationManager manager) {
        manager.carbonServices().queryCarbonEmissionReportsByBillingAccountWithResponse(
            "providers/Microsoft.Billing/billingAccounts/12345678",
            new BillingAccountMonthlySummaryReportQueryFilter()
                .withDateRange(
                    new DateRange().withStart(LocalDate.parse("2024-03-01")).withEnd(LocalDate.parse("2024-05-01")))
                .withCarbonScopeList(
                    Arrays.asList(EmissionScopeEnum.SCOPE1, EmissionScopeEnum.SCOPE2, EmissionScopeEnum.SCOPE3)),
            com.azure.core.util.Context.NONE);
    }
}
