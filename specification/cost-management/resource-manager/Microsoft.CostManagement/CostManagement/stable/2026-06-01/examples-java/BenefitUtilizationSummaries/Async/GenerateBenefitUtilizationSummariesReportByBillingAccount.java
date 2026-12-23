
import com.azure.resourcemanager.costmanagement.models.BenefitKind;
import com.azure.resourcemanager.costmanagement.models.BenefitUtilizationSummariesRequest;
import com.azure.resourcemanager.costmanagement.models.Grain;
import java.time.OffsetDateTime;

/**
 * Samples for GenerateBenefitUtilizationSummariesReport GenerateByBillingAccount.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-06-01/BenefitUtilizationSummaries/Async/GenerateBenefitUtilizationSummariesReportByBillingAccount.json
     */
    /**
     * Sample code: GenerateUtilizationSummariesReportByBillingAccount.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void generateUtilizationSummariesReportByBillingAccount(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.generateBenefitUtilizationSummariesReports().generateByBillingAccount("8099099",
            new BenefitUtilizationSummariesRequest().withGrain(Grain.DAILY)
                .withStartDate(OffsetDateTime.parse("2022-06-01T00:00:00Z"))
                .withEndDate(OffsetDateTime.parse("2022-08-31T00:00:00Z")).withKind(BenefitKind.RESERVATION),
            com.azure.core.util.Context.NONE);
    }
}
