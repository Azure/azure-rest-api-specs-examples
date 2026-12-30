
/**
 * Samples for Accounts Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-12-01/DeleteAccount.json
     */
    /**
     * Sample code: DeleteAccount.
     * 
     * @param manager Entry point to AzureMapsManager.
     */
    public static void deleteAccount(com.azure.resourcemanager.maps.AzureMapsManager manager) {
        manager.accounts().delete("myResourceGroup", "myMapsAccount", com.azure.core.util.Context.NONE);
    }
}
