
/**
 * Samples for Location GetQuotas.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/LocationGetQuotas.json
     */
    /**
     * Sample code: LocationGetQuotas.
     * 
     * @param manager Entry point to BatchManager.
     */
    public static void locationGetQuotas(com.azure.resourcemanager.batch.BatchManager manager) {
        manager.locations().getQuotasWithResponse("japaneast", com.azure.core.util.Context.NONE);
    }
}
