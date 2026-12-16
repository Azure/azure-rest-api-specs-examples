
/**
 * Samples for VolumeGroups ListConnectionParameters.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/VolumeGroups_ListConnectionParameters_MaximumSet_Gen.json
     */
    /**
     * Sample code: VolumeGroups_ListConnectionParameters.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void volumeGroupsListConnectionParameters(
        com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.volumeGroups().listConnectionParametersWithResponse("rgpurestorage", "storagepool-01", "volumegroup-01",
            com.azure.core.util.Context.NONE);
    }
}
