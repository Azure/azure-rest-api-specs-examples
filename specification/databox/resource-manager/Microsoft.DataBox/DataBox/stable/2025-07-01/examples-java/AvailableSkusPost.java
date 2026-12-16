
import com.azure.resourcemanager.databox.models.AvailableSkuRequest;
import com.azure.resourcemanager.databox.models.TransferType;

/**
 * Samples for Service ListAvailableSkusByResourceGroup.
 */
public final class Main {
    /*
     * x-ms-original-file: 2025-07-01/AvailableSkusPost.json
     */
    /**
     * Sample code: AvailableSkusPost.
     * 
     * @param manager Entry point to DataBoxManager.
     */
    public static void availableSkusPost(com.azure.resourcemanager.databox.DataBoxManager manager) {
        manager.services()
            .listAvailableSkusByResourceGroup(
                "YourResourceGroupName", "westus", new AvailableSkuRequest()
                    .withTransferType(TransferType.IMPORT_TO_AZURE).withCountry("XX").withLocation("westus"),
                com.azure.core.util.Context.NONE);
    }
}
