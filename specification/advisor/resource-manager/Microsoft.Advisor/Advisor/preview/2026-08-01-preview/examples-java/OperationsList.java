
/**
 * Samples for Operations List.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-08-01-preview/OperationsList.json
     */
    /**
     * Sample code: OperationsList.
     * 
     * @param manager Entry point to AdvisorManager.
     */
    public static void operationsList(com.azure.resourcemanager.advisor.AdvisorManager manager) {
        manager.operations().list(com.azure.core.util.Context.NONE);
    }
}
