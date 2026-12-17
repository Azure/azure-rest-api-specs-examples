
import com.azure.resourcemanager.purestorageblock.models.ActivateSaaSRequest;

/**
 * Samples for SaaSOperationGroup ActivateResource.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-10-01/SaaSOperationGroup_ActivateSaaS_MaximumSet.json
     */
    /**
     * Sample code: SaaSOperationGroup_ActivateResource.
     * 
     * @param manager Entry point to PureStorageBlockManager.
     */
    public static void
        saaSOperationGroupActivateResource(com.azure.resourcemanager.purestorageblock.PureStorageBlockManager manager) {
        manager.saaSOperationGroups().activateResource(new ActivateSaaSRequest()
            .withSaasGuid("12345678-1234-5678-1234-567812345678").withPublisherId("purestorage1234567890"),
            com.azure.core.util.Context.NONE);
    }
}
