
/**
 * Samples for Settings List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/settingsList.json
     */
    /**
     * Sample code: SettingsList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void settingsList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.settings().listWithResponse("subscriptions/00000000-0000-0000-0000-000000000000",
            com.azure.core.util.Context.NONE);
    }
}
