
/**
 * Samples for UnifiedResilienceItems List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-11-30-preview/UnifiedResilienceItems_List_MinimumSet_Gen.json
     */
    /**
     * Sample code: UnifiedResilienceItems_List_MinimumSet.
     * 
     * @param manager Entry point to ResilienceManagementManager.
     */
    public static void unifiedResilienceItemsListMinimumSet(
        com.azure.resourcemanager.resiliencemanagement.ResilienceManagementManager manager) {
        manager.unifiedResilienceItems().list("sampleServiceGroupName", null, null, com.azure.core.util.Context.NONE);
    }
}
