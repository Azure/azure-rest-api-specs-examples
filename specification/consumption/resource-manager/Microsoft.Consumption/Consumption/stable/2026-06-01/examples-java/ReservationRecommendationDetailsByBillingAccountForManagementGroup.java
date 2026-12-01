
import com.azure.resourcemanager.consumption.models.LookBackPeriod;
import com.azure.resourcemanager.consumption.models.Scope;
import com.azure.resourcemanager.consumption.models.Term;

/**
 * Samples for ReservationRecommendationDetails Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationRecommendationDetailsByBillingAccountForManagementGroup.json
     */
    /**
     * Sample code: ReservationRecommendationDetailsByBillingAccountForManagementGroup.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationRecommendationDetailsByBillingAccountForManagementGroup(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationRecommendationDetails().getWithResponse(
            "providers/Microsoft.Billing/billingAccounts/00000000", Scope.MANAGEMENT_GROUP, "westus", Term.P3Y,
            LookBackPeriod.LAST30DAYS, "Standard_DS13_v2", null,
            "/providers/Microsoft.Management/managementGroups/00000000-0000-0000-0000-000000000000",
            com.azure.core.util.Context.NONE);
    }
}
