
import com.azure.resourcemanager.frontdoor.models.ValidateCustomDomainInput;

/**
 * Samples for FrontDoors ValidateCustomDomain.
 */
public final class Main {
    /*
     * x-ms-original-file: 2026-04-01/FrontdoorValidateCustomDomain.json
     */
    /**
     * Sample code: FrontDoor_ValidateCustomDomain.
     * 
     * @param manager Entry point to FrontDoorManager.
     */
    public static void frontDoorValidateCustomDomain(com.azure.resourcemanager.frontdoor.FrontDoorManager manager) {
        manager.frontDoors().validateCustomDomainWithResponse("rg1", "frontDoor1",
            new ValidateCustomDomainInput().withHostname("www.someDomain.com"), com.azure.core.util.Context.NONE);
    }
}
