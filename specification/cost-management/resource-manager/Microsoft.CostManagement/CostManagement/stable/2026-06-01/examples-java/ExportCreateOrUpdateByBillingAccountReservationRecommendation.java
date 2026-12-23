
import com.azure.resourcemanager.costmanagement.models.CompressionModeType;
import com.azure.resourcemanager.costmanagement.models.DataOverwriteBehaviorType;
import com.azure.resourcemanager.costmanagement.models.DestinationType;
import com.azure.resourcemanager.costmanagement.models.ExportDataset;
import com.azure.resourcemanager.costmanagement.models.ExportDatasetConfiguration;
import com.azure.resourcemanager.costmanagement.models.ExportDefinition;
import com.azure.resourcemanager.costmanagement.models.ExportDeliveryDestination;
import com.azure.resourcemanager.costmanagement.models.ExportDeliveryInfo;
import com.azure.resourcemanager.costmanagement.models.ExportRecurrencePeriod;
import com.azure.resourcemanager.costmanagement.models.ExportSchedule;
import com.azure.resourcemanager.costmanagement.models.ExportType;
import com.azure.resourcemanager.costmanagement.models.FilterItemNames;
import com.azure.resourcemanager.costmanagement.models.FilterItems;
import com.azure.resourcemanager.costmanagement.models.FormatType;
import com.azure.resourcemanager.costmanagement.models.RecurrenceType;
import com.azure.resourcemanager.costmanagement.models.StatusType;
import com.azure.resourcemanager.costmanagement.models.SystemAssignedServiceIdentity;
import com.azure.resourcemanager.costmanagement.models.SystemAssignedServiceIdentityType;
import com.azure.resourcemanager.costmanagement.models.TimeframeType;
import java.time.OffsetDateTime;
import java.util.Arrays;

/**
 * Samples for Exports CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ExportCreateOrUpdateByBillingAccountReservationRecommendation.json
     */
    /**
     * Sample code: ExportCreateOrUpdateByBillingAccountReservationRecommendation.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void exportCreateOrUpdateByBillingAccountReservationRecommendation(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.exports().define("TestExport").withExistingScope("providers/Microsoft.Billing/billingAccounts/123456")
            .withRegion("centralus")
            .withIdentity(
                new SystemAssignedServiceIdentity().withType(SystemAssignedServiceIdentityType.SYSTEM_ASSIGNED))
            .withSchedule(new ExportSchedule().withStatus(StatusType.ACTIVE).withRecurrence(RecurrenceType.DAILY)
                .withRecurrencePeriod(
                    new ExportRecurrencePeriod().withFrom(OffsetDateTime.parse("2023-06-01T00:00:00Z"))
                        .withTo(OffsetDateTime.parse("2023-06-30T00:00:00Z"))))
            .withFormat(FormatType.CSV)
            .withDeliveryInfo(new ExportDeliveryInfo().withDestination(new ExportDeliveryDestination()
                .withType(DestinationType.AZURE_BLOB)
                .withResourceId(
                    "/subscriptions/00000000-0000-0000-0000-000000000000/resourceGroups/MYDEVTESTRG/providers/Microsoft.Storage/storageAccounts/ccmeastusdiag182")
                .withContainer("exports").withRootFolderPath("ad-hoc")))
            .withDefinition(new ExportDefinition().withType(ExportType.RESERVATION_RECOMMENDATIONS)
                .withTimeframe(TimeframeType.MONTH_TO_DATE).withDataSet(
                    new ExportDataset().withConfiguration(new ExportDatasetConfiguration().withDataVersion("2023-05-01")
                        .withFilters(Arrays.asList(
                            new FilterItems().withName(FilterItemNames.RESERVATION_SCOPE).withValue("Single"),
                            new FilterItems().withName(FilterItemNames.RESOURCE_TYPE).withValue("VirtualMachines"),
                            new FilterItems().withName(FilterItemNames.LOOK_BACK_PERIOD).withValue("Last7Days"))))))
            .withPartitionData(true).withDataOverwriteBehavior(DataOverwriteBehaviorType.OVERWRITE_PREVIOUS_REPORT)
            .withCompressionMode(CompressionModeType.GZIP).withExportDescription("This is a test export.").create();
    }
}
