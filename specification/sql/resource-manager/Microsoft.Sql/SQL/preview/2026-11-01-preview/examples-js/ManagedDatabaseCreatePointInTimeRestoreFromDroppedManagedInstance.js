const { SqlManagementClient } = require("@azure/arm-sql");
const { DefaultAzureCredential } = require("@azure/identity");

/**
 * This sample demonstrates how to creates a new database or updates an existing database.
 *
 * @summary creates a new database or updates an existing database.
 * x-ms-original-file: 2026-11-01-preview/ManagedDatabaseCreatePointInTimeRestoreFromDroppedManagedInstance.json
 */
async function createsANewManagedDatabaseUsingPointInTimeRestoreFromADroppedManagedInstance() {
  const credential = new DefaultAzureCredential();
  const subscriptionId = "00000000-1111-2222-3333-444444444444";
  const client = new SqlManagementClient(credential, subscriptionId);
  const result = await client.managedDatabases.createOrUpdate(
    "target-rg",
    "target-mi",
    "restored-database",
    {
      location: "eastus",
      createMode: "PointInTimeRestore",
      restorableDroppedDatabaseId:
        "/subscriptions/00000000-1111-2222-3333-444444444444/providers/Microsoft.Sql/locations/eastus/restorableDroppedManagedInstances/dropped-mi,134300610000000000/restorableDroppedManagedDatabases/source-database,134300607000000000",
      restorePointInTime: new Date("2026-08-01T12:20:00Z"),
    },
  );
  console.log(result);
}
