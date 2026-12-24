
/**
 * Samples for PartnerRegistrations Delete.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerRegistrations_Delete.json
     */
    /**
     * Sample code: PartnerRegistrations_Delete.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void partnerRegistrationsDelete(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerRegistrations().delete("examplerg", "examplePartnerRegistrationName1",
            com.azure.core.util.Context.NONE);
    }
}
