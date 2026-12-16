
/**
 * Samples for AvsStorageContainerVolumes ListByAvsStorageContainer.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/AvsStorageContainerVolumes_ListByAvsStorageContainer_MaximumSet_Gen.json
     */
    /**
     * Sample code: AvsStorageContainerVolumes_ListByAvsStorageContainer.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void avsStorageContainerVolumesListByAvsStorageContainer(
        com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.avsStorageContainerVolumes().listByAvsStorageContainer("rgpurestorage", "storagepool-01",
            "container-01", com.azure.core.util.Context.NONE);
    }
}
