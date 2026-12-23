
import com.azure.resourcemanager.eventgrid.models.Partner;
import java.time.OffsetDateTime;

/**
 * Samples for PartnerConfigurations AuthorizePartner.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-06-15-preview/PartnerConfigurations_AuthorizePartner.json
     */
    /**
     * Sample code: PartnerConfigurations_AuthorizePartner.
     * 
     * @param manager Entry point to EventGridManager.
     */
    public static void
        partnerConfigurationsAuthorizePartner(com.azure.resourcemanager.eventgrid.EventGridManager manager) {
        manager.partnerConfigurations().authorizePartnerWithResponse("examplerg",
            new Partner().withPartnerRegistrationImmutableId("941892bc-f5d0-4d1c-8fb5-477570fc2b71")
                .withPartnerName("Contoso.Finance").withAuthorizationExpirationTimeInUtc(
                    OffsetDateTime.parse("2022-01-28T01:20:55.142Z")),
            com.azure.core.util.Context.NONE);
    }
}
