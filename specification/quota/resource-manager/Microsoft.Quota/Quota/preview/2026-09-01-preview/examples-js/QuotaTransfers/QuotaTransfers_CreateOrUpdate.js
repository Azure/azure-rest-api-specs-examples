const { AzureQuotaExtensionAPI } = require("@azure/arm-quota");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to submit a quota transfer. Idempotent on the URI: a retry with the same body returns the
 * cached outcome and the same `transferId`; a retry with a different financial body
 * returns 409 BodyMismatch.
 *
 * @summary submit a quota transfer. Idempotent on the URI: a retry with the same body returns the
 * cached outcome and the same `transferId`; a retry with a different financial body
 * returns 409 BodyMismatch.
 * x-ms-original-file: 2026-09-01-preview/QuotaTransfers/QuotaTransfers_CreateOrUpdate.json
 */
async function quotaTransfersCreateOrUpdateDonorSubmit() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "aaaaaaaa-bbbb-cccc-dddd-000000000001";
  const client = new AzureQuotaExtensionAPI(credential, subscriptionId);
  const result = await client.quotaTransfers.createOrUpdate(
    "Microsoft.Compute",
    "eastus",
    "compute-stdDv5-uplift-101",
    {
      properties: {
        displayName: "Move 50 Dv5 vCPU to recipient",
        comment: "Backfill for new prod fleet rollout.",
        destinationSubscriptionId: "aaaaaaaa-bbbb-cccc-dddd-000000000002",
        resourceName: "standardDv5Family",
        amount: 50,
        autoApprove: false,
      },
    },
  );
  console.log(result);
}
