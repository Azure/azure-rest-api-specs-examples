
import com.azure.resourcemanager.carbonoptimization.models.BillingAccountCategoryTypeEnum;
import com.azure.resourcemanager.carbonoptimization.models.BillingAccountItemDetailsReportQueryFilter;
import com.azure.resourcemanager.carbonoptimization.models.BillingAccountOrderByColumnEnum;
import com.azure.resourcemanager.carbonoptimization.models.DateRange;
import com.azure.resourcemanager.carbonoptimization.models.EmissionScopeEnum;
import com.azure.resourcemanager.carbonoptimization.models.SortDirectionEnum;
import java.time.LocalDate;
import java.util.Arrays;

/**
 * Samples for CarbonService QueryCarbonEmissionReportsByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-05-01-preview/queryCarbonEmissionsByBillingAccountSubscriptionItemDetailsReport.json
     */
    /**
     * Sample code: QueryCarbonEmission By BillingAccount Subscription Item Details Report.
     * 
     * @param manager Entry point to CarbonOptimizationManager.
     */
    public static void queryCarbonEmissionByBillingAccountSubscriptionItemDetailsReport(
        com.azure.resourcemanager.carbonoptimization.CarbonOptimizationManager manager) {
        manager.carbonServices().queryCarbonEmissionReportsByBillingAccountWithResponse(
            "providers/Microsoft.Billing/billingAccounts/12345678",
            new BillingAccountItemDetailsReportQueryFilter()
                .withDateRange(
                    new DateRange().withStart(LocalDate.parse("2024-05-01")).withEnd(LocalDate.parse("2024-05-01")))
                .withCarbonScopeList(Arrays.asList(EmissionScopeEnum.SCOPE1, EmissionScopeEnum.SCOPE3))
                .withCategoryType(BillingAccountCategoryTypeEnum.SUBSCRIPTION).withPageSize(100)
                .withOrderBy(BillingAccountOrderByColumnEnum.LATEST_MONTH_EMISSIONS)
                .withSortDirection(SortDirectionEnum.DESC),
            com.azure.core.util.Context.NONE);
    }
}
