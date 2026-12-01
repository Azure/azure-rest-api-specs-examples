
import com.azure.resourcemanager.consumption.models.Datagrain;

/**
 * Samples for ReservationsSummaries List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationSummariesDailyWithBillingAccountId.json
     */
    /**
     * Sample code: ReservationSummariesDailyWithBillingAccountId.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationSummariesDailyWithBillingAccountId(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationsSummaries().list("providers/Microsoft.Billing/billingAccounts/12345", Datagrain.DAILY, null,
            null, "properties/usageDate ge 2017-10-01 AND properties/usageDate le 2017-11-20", null, null,
            com.azure.core.util.Context.NONE);
    }
}
