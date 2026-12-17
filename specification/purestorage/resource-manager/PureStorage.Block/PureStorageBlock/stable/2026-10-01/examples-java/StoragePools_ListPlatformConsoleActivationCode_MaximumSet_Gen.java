
/**
 * Samples for StoragePools ListPlatformConsoleActivationCode.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/StoragePools_ListPlatformConsoleActivationCode_MaximumSet_Gen.json
     */
    /**
     * Sample code: StoragePools_ListPlatformConsoleActivationCode.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void storagePoolsListPlatformConsoleActivationCode(
        com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.storagePools().listPlatformConsoleActivationCodeWithResponse("rgpurestorage", "storagepool-01",
            com.azure.core.util.Context.NONE);
    }
}
