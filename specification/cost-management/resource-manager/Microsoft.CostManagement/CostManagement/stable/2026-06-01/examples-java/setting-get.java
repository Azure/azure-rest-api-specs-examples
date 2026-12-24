
import com.azure.resourcemanager.costmanagement.models.SettingType;

/**
 * Samples for Settings GetByScope.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/setting-get.json
     */
    /**
     * Sample code: SettingByScope.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void settingByScope(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.settings().getByScopeWithResponse("subscriptions/00000000-0000-0000-0000-000000000000",
            SettingType.TAGINHERITANCE, com.azure.core.util.Context.NONE);
    }
}
