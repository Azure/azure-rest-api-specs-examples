
import com.azure.resourcemanager.consumption.models.LookBackPeriod;
import com.azure.resourcemanager.consumption.models.Scope;
import com.azure.resourcemanager.consumption.models.Term;

/**
 * Samples for ReservationRecommendationDetails Get.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/ReservationRecommendationDetailsByResourceGroup.json
     */
    /**
     * Sample code: ReservationRecommendationsByResourceGroup-Legacy.
     * 
     * @param manager Entry point to ConsumptionManager.
     */
    public static void reservationRecommendationsByResourceGroupLegacy(
        com.azure.resourcemanager.consumption.ConsumptionManager manager) {
        manager.reservationRecommendationDetails().getWithResponse(
            "subscriptions/00000000-0000-0000-0000-00000000/resourceGroups/testGroup", Scope.SINGLE, "westus", Term.P3Y,
            LookBackPeriod.LAST30DAYS, "Standard_DS13_v2", null, null, com.azure.core.util.Context.NONE);
    }
}
