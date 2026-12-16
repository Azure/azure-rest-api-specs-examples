
import com.azure.resourcemanager.carbonoptimization.models.BillingAccountCategoryTypeEnum;
import com.azure.resourcemanager.carbonoptimization.models.BillingAccountTopItemsMonthlySummaryReportQueryFilter;
import com.azure.resourcemanager.carbonoptimization.models.DateRange;
import com.azure.resourcemanager.carbonoptimization.models.EmissionScopeEnum;
import java.time.LocalDate;
import java.util.Arrays;

/**
 * Samples for CarbonService QueryCarbonEmissionReportsByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-05-01-preview/queryCarbonEmissionsByBillingAccountTopNSubscriptionItemsMonthlyReport.json
     */
    /**
     * Sample code: QueryCarbonEmission By BillingAccount Top N Subscriptions Monthly Report.
     * 
     * @param manager Entry point to CarbonOptimizationManager.
     */
    public static void queryCarbonEmissionByBillingAccountTopNSubscriptionsMonthlyReport(
        com.azure.resourcemanager.carbonoptimization.CarbonOptimizationManager manager) {
        manager.carbonServices().queryCarbonEmissionReportsByBillingAccountWithResponse(
            "providers/Microsoft.Billing/billingAccounts/12345678",
            new BillingAccountTopItemsMonthlySummaryReportQueryFilter()
                .withDateRange(
                    new DateRange().withStart(LocalDate.parse("2024-03-01")).withEnd(LocalDate.parse("2024-05-01")))
                .withCarbonScopeList(Arrays.asList(EmissionScopeEnum.SCOPE1, EmissionScopeEnum.SCOPE3))
                .withCategoryType(BillingAccountCategoryTypeEnum.SUBSCRIPTION).withTopItems(2),
            com.azure.core.util.Context.NONE);
    }
}
