
import com.azure.resourcemanager.consumption.models.Datagrain;

/**
 * Samples for ReservationsSummaries ListByReservationOrder.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationSummariesMonthly.json
     */
    /**
     * Sample code: ReservationSummariesMonthly.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationSummariesMonthly(com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationsSummaries().listByReservationOrder("00000000-0000-0000-0000-000000000000",
            Datagrain.MONTHLY, null, com.azure.core.util.Context.NONE);
    }
}
