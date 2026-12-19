const { AzureResilienceManagementClient } = require("@azure/arm-resiliencemanagement");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to updates a recovery configuration profile. Omitted fields remain unchanged.
 *
 * @summary updates a recovery configuration profile. Omitted fields remain unchanged.
 * x-ms-original-file: 2026-11-30-preview/RecoveryConfigProfiles_Update_SqlDatabase.json
 */
async function recoveryConfigProfilesUpdateSqlDatabase() {
  const credential = new DefaultAzureCredential();
  const client = new AzureResilienceManagementClient(credential);
  const result = await client.recoveryConfigProfiles.update(
    "contoso-service-group",
    "cyber-plan",
    "sql-database-default",
    {
      properties: {
        workloadConfig: { workloadType: "SqlDatabaseInAzureVm" },
        recoveryPointPolicy: {
          type: "Random",
          lookbackDuration: "P10D",
          backupType: ["Streaming", "Snapshot"],
          recoveryPointHealthStatus: "HealthyOnly",
        },
      },
    },
  );
  console.log(result);
}
