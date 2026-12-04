
/**
 * Samples for ZkpRollups Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/ZkpRollups_Delete.json
     */
    /**
     * Sample code: DeleteZkpRollup.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void deleteZkpRollup(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.zkpRollups().delete("testrg", "Jack", com.azure.core.util.Context.NONE);
    }
}
