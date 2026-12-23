
/**
 * Samples for Operations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-01/OperationList.json
     */
    /**
     * Sample code: OperationList.
     * 
     * @param manager Entry point to CostManagementManager.
     */
    public static void operationList(com.azure.resourcemanager.costmanagement.CostManagementManager manager) {
        manager.operations().list(com.azure.core.util.Context.NONE);
    }
}
