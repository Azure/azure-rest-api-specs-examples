
/**
 * Samples for ZkpRollups GetByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-09-01-preview/ZkpRollups_Get.json
     */
    /**
     * Sample code: GetZkpRollup.
     * 
     * @param manager Entry point to DigitalAssetsManager.
     */
    public static void getZkpRollup(com.azure.resourcemanager.digitalassets.DigitalAssetsManager manager) {
        manager.zkpRollups().getByResourceGroupWithResponse("testrg", "Jack", com.azure.core.util.Context.NONE);
    }
}
