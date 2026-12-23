
import com.azure.resourcemanager.costmanagement.models.BudgetComparisonExpression;
import com.azure.resourcemanager.costmanagement.models.BudgetFilter;
import com.azure.resourcemanager.costmanagement.models.BudgetNotificationOperatorType;
import com.azure.resourcemanager.costmanagement.models.BudgetOperatorType;
import com.azure.resourcemanager.costmanagement.models.BudgetTimePeriod;
import com.azure.resourcemanager.costmanagement.models.CategoryType;
import com.azure.resourcemanager.costmanagement.models.CultureCode;
import com.azure.resourcemanager.costmanagement.models.Frequency;
import com.azure.resourcemanager.costmanagement.models.Notification;
import com.azure.resourcemanager.costmanagement.models.TimeGrainType;
import java.time.OffsetDateTime;
import java.util.Arrays;
import java.util.HashMap;
import java.util.Map;

/**
 * Samples for Budgets CreateOrUpdate.
 */
public final class Main {
    /*
     * x-ms-original-file:
     * 2026-06-01/Budgets/CreateOrUpdate/ReservationUtilization/EA/BillingAccountEA-AlertRule-ReservationIdFilter.json
     */
    /**
     * Sample code: CreateOrUpdate-ReservationUtilization-BillingAccountEA-AlertRule-ReservationIdFilter.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void createOrUpdateReservationUtilizationBillingAccountEAAlertRuleReservationIdFilter(
        com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.budgets().define("TestAlertRule")
            .withExistingScope("providers/Microsoft.Billing/billingAccounts/123456").withETag("\"1d34d016a593709\"")
            .withCategory(CategoryType.RESERVATION_UTILIZATION).withTimeGrain(TimeGrainType.LAST7DAYS)
            .withTimePeriod(new BudgetTimePeriod().withStartDate(OffsetDateTime.parse("2023-04-01T00:00:00Z"))
                .withEndDate(OffsetDateTime.parse("2025-04-01T00:00:00Z")))
            .withFilter(new BudgetFilter().withDimensions(
                new BudgetComparisonExpression().withName("ReservationId").withOperator(BudgetOperatorType.IN)
                    .withValues(Arrays.asList("00000000-0000-0000-0000-000000000000",
                        "00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000002"))))
            .withNotifications(mapOf("Actual_LessThan_99_Percent",
                new Notification().withEnabled(true).withOperator(BudgetNotificationOperatorType.LESS_THAN)
                    .withThreshold(99.0).withFrequency(Frequency.WEEKLY)
                    .withContactEmails(Arrays.asList("johndoe@contoso.com", "janesmith@contoso.com"))
                    .withLocale(CultureCode.EN_US)))
            .create();
    }

    // Use "Map.of" if available
    @SuppressWarnings("unchecked")
    private static <T> Map<String, T> mapOf(Object... inputs) {
        Map<String, T> map = new HashMap<>();
        for (int i = 0; i < inputs.length; i += 2) {
            String key = (String) inputs[i];
            T value = (T) inputs[i + 1];
            map.put(key, value);
        }
        return map;
    }
}
