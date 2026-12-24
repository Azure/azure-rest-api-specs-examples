
import com.azure.resourcemanager.costmanagement.models.BenefitUtilizationSummariesRequest;
import com.azure.resourcemanager.costmanagement.models.Grain;
import java.time.OffsetDateTime;

/**
 * Samples for GenerateBenefitUtilizationSummariesReport GenerateByReservationOrderId.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-06-01/BenefitUtilizationSummaries/Async/GenerateBenefitUtilizationSummariesReportByReservationOrder.json
     */
    /**
     * Sample code: GenerateUtilizationSummariesReportByReservationOrder.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void generateUtilizationSummariesReportByReservationOrder(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.generateBenefitUtilizationSummariesReports().generateByReservationOrderId(
            "00000000-0000-0000-0000-000000000000",
            new BenefitUtilizationSummariesRequest().withGrain(Grain.DAILY)
                .withStartDate(OffsetDateTime.parse("2022-06-01T00:00:00Z"))
                .withEndDate(OffsetDateTime.parse("2022-08-31T00:00:00Z")),
            com.azure.core.util.Context.NONE);
    }
}
