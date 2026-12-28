using Azure;
using Azure.ResourceManager;
using System;
using System.Threading.Tasks;
using Azure.Core;
using Azure.Identity;
using Azure.ResourceManager.PostgreSql.FlexibleServers.Models;
using Azure.ResourceManager.PostgreSql.FlexibleServers;

// Generated from example definition: specification/postgresql/resource-manager/Microsoft.DBforPostgreSQL/stable/2025-08-01/examples/AdministratorsMicrosoftEntraAdd.json
// this example is just showing the usage of "AdministratorsMicrosoftEntra_CreateOrUpdate" operation, for the dependent resources, they will have to be created separately.

// get your azure access token, for more details of how Azure SDK get your access token, please refer to https://learn.microsoft.com/en-us/dotnet/azure/sdk/authentication?tabs=command-line
TokenCredential cred = new DefaultAzureCredential();
// authenticate your client
ArmClient client = new ArmClient(cred);

// this example assumes you already have this PostgreSqlFlexibleServerResource created on azure
// for more information of creating PostgreSqlFlexibleServerResource, please refer to the document of PostgreSqlFlexibleServerResource
string subscriptionId = "ffffffff-ffff-ffff-ffff-ffffffffffff";
string resourceGroupName = "exampleresourcegroup";
string serverName = "exampleserver";
ResourceIdentifier postgreSqlFlexibleServerResourceId = PostgreSqlFlexibleServerResource.CreateResourceIdentifier(subscriptionId, resourceGroupName, serverName);
PostgreSqlFlexibleServerResource postgreSqlFlexibleServer = FlexibleServersExtensions.GetPostgreSqlFlexibleServerResource(client, postgreSqlFlexibleServerResourceId);

// get the collection of this PostgreSqlFlexibleServerMicrosoftEntraAdministratorResource
PostgreSqlFlexibleServerMicrosoftEntraAdministratorCollection collection = postgreSqlFlexibleServer.GetPostgreSqlFlexibleServerMicrosoftEntraAdministrators();

// invoke the operation
string objectId = "oooooooo-oooo-oooo-oooo-oooooooooooo";
PostgreSqlFlexibleServerMicrosoftEntraAdministratorCreateOrUpdateContent content = new PostgreSqlFlexibleServerMicrosoftEntraAdministratorCreateOrUpdateContent
{
    PrincipalType = PostgreSqlFlexibleServerPrincipalType.User,
    PrincipalName = "exampleuser@contoso.com",
    TenantId = Guid.Parse("tttttttt-tttt-tttt-tttt-tttttttttttt"),
};
ArmOperation<PostgreSqlFlexibleServerMicrosoftEntraAdministratorResource> lro = await collection.CreateOrUpdateAsync(WaitUntil.Completed, objectId, content);
PostgreSqlFlexibleServerMicrosoftEntraAdministratorResource result = lro.Value;

// the variable result is a resource, you could call other operations on this instance as well
// but just for demo, we get its data from this resource instance
PostgreSqlFlexibleServerMicrosoftEntraAdministratorData resourceData = result.Data;
// for demo we just print out the id
Console.WriteLine($"Succeeded on id: {resourceData.Id}");
