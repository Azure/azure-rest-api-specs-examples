const { AzureResilienceManagementClient } = require("@azure/arm-resiliencemanagement");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to create a RecoveryPlan
 *
 * @summary create a RecoveryPlan
 * x-ms-original-file: 2026-11-30-preview/RecoveryPlans_CreateOrUpdate_CyberRecovery.json
 */
async function recoveryPlansCreateOrUpdateCyberRecovery() {
  const credential = new DefaultAzureCredential();
  const client = new AzureResilienceManagementClient(credential);
  const result = await client.recoveryPlans.createOrUpdate("contoso-service-group", "cyber-plan", {
    properties: {
      planType: "CyberRecovery",
      planDescription: "Cyber recovery plan",
      recoveryGroupsSetting: {
        defaultGroup: {
          properties: {
            groupUniqueId: "b7e2a1c4-9f3b-4e2d-8c6a-2f7e4d1b5a9f",
            orderId: 0,
            description: "Foundation services",
          },
        },
        additionalGroups: [
          {
            properties: {
              groupUniqueId: "5d3c2b1a-8e7f-4a6b-9c0d-1e2f3a4b5c6d",
              orderId: 1,
              description: "Tier 1 applications",
              resiliencyGroupProperties: {
                resiliencyType: "CyberResiliency",
                recoveryConfigProfileAssociations: [
                  {
                    workloadType: "AzureVm",
                    recoveryConfigProfileId:
                      "/providers/Microsoft.Management/serviceGroups/contoso-service-group/providers/Microsoft.AzureResilienceManagement/recoveryPlans/cyber-plan/recoveryConfigProfiles/azure-vm-default",
                  },
                ],
              },
            },
          },
        ],
      },
      resiliencyPlanProperties: {
        resiliencyType: "CyberResiliency",
        targetEnvironment: {
          targetSubscriptionIds: ["12345678-1234-1234-1234-123456789012"],
          targetLocations: ["eastus2"],
        },
      },
    },
    identity: {
      type: "UserAssigned",
      userAssignedIdentities: {
        "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/cyber-recovery-rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/cyber-recovery-identity":
          {},
      },
    },
  });
  console.log(result);
}
