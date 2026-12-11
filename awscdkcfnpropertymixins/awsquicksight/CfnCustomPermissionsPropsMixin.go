package awsquicksight

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsquicksight/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a custom permissions profile.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnCustomPermissionsPropsMixin := awscdkcfnpropertymixins.Aws_quicksight.NewCfnCustomPermissionsPropsMixin(&CfnCustomPermissionsMixinProps{
//   	AwsAccountId: jsii.String("awsAccountId"),
//   	Capabilities: &CapabilitiesProperty{
//   		AccessAppsNativeDataStore: jsii.String("accessAppsNativeDataStore"),
//   		Action: jsii.String("action"),
//   		AddOrRunAnomalyDetectionForAnalyses: jsii.String("addOrRunAnomalyDetectionForAnalyses"),
//   		AdobeAnalyticsDataSource: jsii.String("adobeAnalyticsDataSource"),
//   		AmazonBedrockArsAction: jsii.String("amazonBedrockArsAction"),
//   		AmazonBedrockFsAction: jsii.String("amazonBedrockFsAction"),
//   		AmazonBedrockKrsAction: jsii.String("amazonBedrockKrsAction"),
//   		AmazonSThreeAction: jsii.String("amazonSThreeAction"),
//   		Analysis: jsii.String("analysis"),
//   		ApproveFlowShareRequests: jsii.String("approveFlowShareRequests"),
//   		Apps: jsii.String("apps"),
//   		AsanaAction: jsii.String("asanaAction"),
//   		AthenaDataSource: jsii.String("athenaDataSource"),
//   		AuroraDataSource: jsii.String("auroraDataSource"),
//   		Automate: jsii.String("automate"),
//   		BambooHrAction: jsii.String("bambooHrAction"),
//   		BedrockManagedKnowledgeBase: jsii.String("bedrockManagedKnowledgeBase"),
//   		BoxAgentAction: jsii.String("boxAgentAction"),
//   		BoxKnowledgeBase: jsii.String("boxKnowledgeBase"),
//   		BuildCalculatedFieldWithQ: jsii.String("buildCalculatedFieldWithQ"),
//   		CanvaAgentAction: jsii.String("canvaAgentAction"),
//   		ChatAgent: jsii.String("chatAgent"),
//   		ComprehendAction: jsii.String("comprehendAction"),
//   		ComprehendMedicalAction: jsii.String("comprehendMedicalAction"),
//   		ConfluenceAction: jsii.String("confluenceAction"),
//   		ConfluenceKnowledgeBase: jsii.String("confluenceKnowledgeBase"),
//   		CreateAdobeAnalyticsDataSource: jsii.String("createAdobeAnalyticsDataSource"),
//   		CreateAndUpdateAmazonBedrockArsAction: jsii.String("createAndUpdateAmazonBedrockArsAction"),
//   		CreateAndUpdateAmazonBedrockFsAction: jsii.String("createAndUpdateAmazonBedrockFsAction"),
//   		CreateAndUpdateAmazonBedrockKrsAction: jsii.String("createAndUpdateAmazonBedrockKrsAction"),
//   		CreateAndUpdateAmazonSThreeAction: jsii.String("createAndUpdateAmazonSThreeAction"),
//   		CreateAndUpdateApps: jsii.String("createAndUpdateApps"),
//   		CreateAndUpdateAsanaAction: jsii.String("createAndUpdateAsanaAction"),
//   		CreateAndUpdateBambooHrAction: jsii.String("createAndUpdateBambooHrAction"),
//   		CreateAndUpdateBedrockManagedKnowledgeBase: jsii.String("createAndUpdateBedrockManagedKnowledgeBase"),
//   		CreateAndUpdateBoxAgentAction: jsii.String("createAndUpdateBoxAgentAction"),
//   		CreateAndUpdateBoxKnowledgeBase: jsii.String("createAndUpdateBoxKnowledgeBase"),
//   		CreateAndUpdateCanvaAgentAction: jsii.String("createAndUpdateCanvaAgentAction"),
//   		CreateAndUpdateComprehendAction: jsii.String("createAndUpdateComprehendAction"),
//   		CreateAndUpdateComprehendMedicalAction: jsii.String("createAndUpdateComprehendMedicalAction"),
//   		CreateAndUpdateConfluenceAction: jsii.String("createAndUpdateConfluenceAction"),
//   		CreateAndUpdateConfluenceKnowledgeBase: jsii.String("createAndUpdateConfluenceKnowledgeBase"),
//   		CreateAndUpdateDashboardEmailReports: jsii.String("createAndUpdateDashboardEmailReports"),
//   		CreateAndUpdateDatasets: jsii.String("createAndUpdateDatasets"),
//   		CreateAndUpdateDataSources: jsii.String("createAndUpdateDataSources"),
//   		CreateAndUpdateFactSetAction: jsii.String("createAndUpdateFactSetAction"),
//   		CreateAndUpdateGenericHttpAction: jsii.String("createAndUpdateGenericHttpAction"),
//   		CreateAndUpdateGithubAction: jsii.String("createAndUpdateGithubAction"),
//   		CreateAndUpdateGoogleCalendarAction: jsii.String("createAndUpdateGoogleCalendarAction"),
//   		CreateAndUpdateGoogleDriveKnowledgeBase: jsii.String("createAndUpdateGoogleDriveKnowledgeBase"),
//   		CreateAndUpdateHubspotAction: jsii.String("createAndUpdateHubspotAction"),
//   		CreateAndUpdateHuggingFaceAction: jsii.String("createAndUpdateHuggingFaceAction"),
//   		CreateAndUpdateIdcKnowledgeBase: jsii.String("createAndUpdateIdcKnowledgeBase"),
//   		CreateAndUpdateIntercomAction: jsii.String("createAndUpdateIntercomAction"),
//   		CreateAndUpdateJiraAction: jsii.String("createAndUpdateJiraAction"),
//   		CreateAndUpdateKnowledgeBases: jsii.String("createAndUpdateKnowledgeBases"),
//   		CreateAndUpdateLinearAction: jsii.String("createAndUpdateLinearAction"),
//   		CreateAndUpdateMcpAction: jsii.String("createAndUpdateMcpAction"),
//   		CreateAndUpdateMondayAction: jsii.String("createAndUpdateMondayAction"),
//   		CreateAndUpdateMsExchangeAction: jsii.String("createAndUpdateMsExchangeAction"),
//   		CreateAndUpdateMsTeamsAction: jsii.String("createAndUpdateMsTeamsAction"),
//   		CreateAndUpdateNewRelicAction: jsii.String("createAndUpdateNewRelicAction"),
//   		CreateAndUpdateNotionAction: jsii.String("createAndUpdateNotionAction"),
//   		CreateAndUpdateOneDriveAction: jsii.String("createAndUpdateOneDriveAction"),
//   		CreateAndUpdateOneDriveKnowledgeBase: jsii.String("createAndUpdateOneDriveKnowledgeBase"),
//   		CreateAndUpdateOpenApiAction: jsii.String("createAndUpdateOpenApiAction"),
//   		CreateAndUpdatePagerDutyAction: jsii.String("createAndUpdatePagerDutyAction"),
//   		CreateAndUpdateQBusinessKnowledgeBase: jsii.String("createAndUpdateQBusinessKnowledgeBase"),
//   		CreateAndUpdateS3KnowledgeBase: jsii.String("createAndUpdateS3KnowledgeBase"),
//   		CreateAndUpdateSalesforceAction: jsii.String("createAndUpdateSalesforceAction"),
//   		CreateAndUpdateSandPGlobalEnergyAction: jsii.String("createAndUpdateSandPGlobalEnergyAction"),
//   		CreateAndUpdateSandPgmiAction: jsii.String("createAndUpdateSandPgmiAction"),
//   		CreateAndUpdateSapBillOfMaterialAction: jsii.String("createAndUpdateSapBillOfMaterialAction"),
//   		CreateAndUpdateSapBusinessPartnerAction: jsii.String("createAndUpdateSapBusinessPartnerAction"),
//   		CreateAndUpdateSapMaterialStockAction: jsii.String("createAndUpdateSapMaterialStockAction"),
//   		CreateAndUpdateSapPhysicalInventoryAction: jsii.String("createAndUpdateSapPhysicalInventoryAction"),
//   		CreateAndUpdateSapProductMasterDataAction: jsii.String("createAndUpdateSapProductMasterDataAction"),
//   		CreateAndUpdateServiceNowAction: jsii.String("createAndUpdateServiceNowAction"),
//   		CreateAndUpdateSharePointAction: jsii.String("createAndUpdateSharePointAction"),
//   		CreateAndUpdateSharePointKnowledgeBase: jsii.String("createAndUpdateSharePointKnowledgeBase"),
//   		CreateAndUpdateSlackAction: jsii.String("createAndUpdateSlackAction"),
//   		CreateAndUpdateSmartsheetAction: jsii.String("createAndUpdateSmartsheetAction"),
//   		CreateAndUpdateTextractAction: jsii.String("createAndUpdateTextractAction"),
//   		CreateAndUpdateThemes: jsii.String("createAndUpdateThemes"),
//   		CreateAndUpdateThresholdAlerts: jsii.String("createAndUpdateThresholdAlerts"),
//   		CreateAndUpdateWebCrawlerKnowledgeBase: jsii.String("createAndUpdateWebCrawlerKnowledgeBase"),
//   		CreateAndUpdateZendeskAction: jsii.String("createAndUpdateZendeskAction"),
//   		CreateAthenaDataSource: jsii.String("createAthenaDataSource"),
//   		CreateAuroraDataSource: jsii.String("createAuroraDataSource"),
//   		CreateChatAgents: jsii.String("createChatAgents"),
//   		CreateDashboardExecutiveSummaryWithQ: jsii.String("createDashboardExecutiveSummaryWithQ"),
//   		CreateDatabricksDataSource: jsii.String("createDatabricksDataSource"),
//   		CreateDb2DataSource: jsii.String("createDb2DataSource"),
//   		CreateDenodoDataSource: jsii.String("createDenodoDataSource"),
//   		CreateDocumentDbDataSource: jsii.String("createDocumentDbDataSource"),
//   		CreateDremioDataSource: jsii.String("createDremioDataSource"),
//   		CreateDynamoDbDataSource: jsii.String("createDynamoDbDataSource"),
//   		CreateExasolDataSource: jsii.String("createExasolDataSource"),
//   		CreateFileDataSource: jsii.String("createFileDataSource"),
//   		CreateGitHubDataSource: jsii.String("createGitHubDataSource"),
//   		CreateGoogleAnalyticsDataSource: jsii.String("createGoogleAnalyticsDataSource"),
//   		CreateGoogleBigQueryDataSource: jsii.String("createGoogleBigQueryDataSource"),
//   		CreateGoogleSheetsDataSource: jsii.String("createGoogleSheetsDataSource"),
//   		CreateImpalaDataSource: jsii.String("createImpalaDataSource"),
//   		CreateJiraDataSource: jsii.String("createJiraDataSource"),
//   		CreateMariaDbDataSource: jsii.String("createMariaDbDataSource"),
//   		CreateMongoAtlasDataSource: jsii.String("createMongoAtlasDataSource"),
//   		CreateMongoDbDataSource: jsii.String("createMongoDbDataSource"),
//   		CreateMySqlDataSource: jsii.String("createMySqlDataSource"),
//   		CreateOpenSearchDataSource: jsii.String("createOpenSearchDataSource"),
//   		CreateOracleDataSource: jsii.String("createOracleDataSource"),
//   		CreatePayPalDataSource: jsii.String("createPayPalDataSource"),
//   		CreatePostgreSqlDataSource: jsii.String("createPostgreSqlDataSource"),
//   		CreatePrestoDataSource: jsii.String("createPrestoDataSource"),
//   		CreateRadiantDataSource: jsii.String("createRadiantDataSource"),
//   		CreateRdsDataSource: jsii.String("createRdsDataSource"),
//   		CreateRedshiftAutoDiscoveredDataSource: jsii.String("createRedshiftAutoDiscoveredDataSource"),
//   		CreateRedshiftManualDataSource: jsii.String("createRedshiftManualDataSource"),
//   		CreateS3AnalyticsDataSource: jsii.String("createS3AnalyticsDataSource"),
//   		CreateS3DataSource: jsii.String("createS3DataSource"),
//   		CreateS3TablesDataSource: jsii.String("createS3TablesDataSource"),
//   		CreateSalesforceDataSource: jsii.String("createSalesforceDataSource"),
//   		CreateSapHanaDataSource: jsii.String("createSapHanaDataSource"),
//   		CreateServiceNowDataSource: jsii.String("createServiceNowDataSource"),
//   		CreateSharedFolders: jsii.String("createSharedFolders"),
//   		CreateSnowflakeDataSource: jsii.String("createSnowflakeDataSource"),
//   		CreateSpaces: jsii.String("createSpaces"),
//   		CreateSparkDataSource: jsii.String("createSparkDataSource"),
//   		CreateSpiceDataset: jsii.String("createSpiceDataset"),
//   		CreateSqlServerDataSource: jsii.String("createSqlServerDataSource"),
//   		CreateSquareDataSource: jsii.String("createSquareDataSource"),
//   		CreateStarburstDataSource: jsii.String("createStarburstDataSource"),
//   		CreateTeradataDataSource: jsii.String("createTeradataDataSource"),
//   		CreateTimestreamDataSource: jsii.String("createTimestreamDataSource"),
//   		CreateTrinoDataSource: jsii.String("createTrinoDataSource"),
//   		CreateTwitterDataSource: jsii.String("createTwitterDataSource"),
//   		Dashboard: jsii.String("dashboard"),
//   		DatabricksDataSource: jsii.String("databricksDataSource"),
//   		Db2DataSource: jsii.String("db2DataSource"),
//   		DenodoDataSource: jsii.String("denodoDataSource"),
//   		DocumentDbDataSource: jsii.String("documentDbDataSource"),
//   		DremioDataSource: jsii.String("dremioDataSource"),
//   		DynamoDbDataSource: jsii.String("dynamoDbDataSource"),
//   		EditVisualWithQ: jsii.String("editVisualWithQ"),
//   		ExasolDataSource: jsii.String("exasolDataSource"),
//   		ExportToCsv: jsii.String("exportToCsv"),
//   		ExportToCsvInScheduledReports: jsii.String("exportToCsvInScheduledReports"),
//   		ExportToExcel: jsii.String("exportToExcel"),
//   		ExportToExcelInScheduledReports: jsii.String("exportToExcelInScheduledReports"),
//   		ExportToPdf: jsii.String("exportToPdf"),
//   		ExportToPdfInScheduledReports: jsii.String("exportToPdfInScheduledReports"),
//   		Extension: jsii.String("extension"),
//   		FactSetAction: jsii.String("factSetAction"),
//   		FileDataSource: jsii.String("fileDataSource"),
//   		Flow: jsii.String("flow"),
//   		GenericHttpAction: jsii.String("genericHttpAction"),
//   		GithubAction: jsii.String("githubAction"),
//   		GitHubDataSource: jsii.String("gitHubDataSource"),
//   		GoogleAnalyticsDataSource: jsii.String("googleAnalyticsDataSource"),
//   		GoogleBigQueryDataSource: jsii.String("googleBigQueryDataSource"),
//   		GoogleCalendarAction: jsii.String("googleCalendarAction"),
//   		GoogleDriveKnowledgeBase: jsii.String("googleDriveKnowledgeBase"),
//   		GoogleSheetsDataSource: jsii.String("googleSheetsDataSource"),
//   		HubspotAction: jsii.String("hubspotAction"),
//   		HuggingFaceAction: jsii.String("huggingFaceAction"),
//   		IdcKnowledgeBase: jsii.String("idcKnowledgeBase"),
//   		ImpalaDataSource: jsii.String("impalaDataSource"),
//   		InboundEmailTrigger: jsii.String("inboundEmailTrigger"),
//   		IncludeContentInScheduledReportsEmail: jsii.String("includeContentInScheduledReportsEmail"),
//   		IntercomAction: jsii.String("intercomAction"),
//   		InvokeAppsAiInference: jsii.String("invokeAppsAiInference"),
//   		JiraAction: jsii.String("jiraAction"),
//   		JiraDataSource: jsii.String("jiraDataSource"),
//   		KnowledgeBase: jsii.String("knowledgeBase"),
//   		LinearAction: jsii.String("linearAction"),
//   		ManageSharedFolders: jsii.String("manageSharedFolders"),
//   		MariaDbDataSource: jsii.String("mariaDbDataSource"),
//   		McpAction: jsii.String("mcpAction"),
//   		MondayAction: jsii.String("mondayAction"),
//   		MongoAtlasDataSource: jsii.String("mongoAtlasDataSource"),
//   		MongoDbDataSource: jsii.String("mongoDbDataSource"),
//   		MsExchangeAction: jsii.String("msExchangeAction"),
//   		MsTeamsAction: jsii.String("msTeamsAction"),
//   		MySqlDataSource: jsii.String("mySqlDataSource"),
//   		NewRelicAction: jsii.String("newRelicAction"),
//   		NotionAction: jsii.String("notionAction"),
//   		OneDriveAction: jsii.String("oneDriveAction"),
//   		OneDriveKnowledgeBase: jsii.String("oneDriveKnowledgeBase"),
//   		OpenApiAction: jsii.String("openApiAction"),
//   		OpenSearchDataSource: jsii.String("openSearchDataSource"),
//   		OracleDataSource: jsii.String("oracleDataSource"),
//   		PagerDutyAction: jsii.String("pagerDutyAction"),
//   		PayPalDataSource: jsii.String("payPalDataSource"),
//   		PerformFlowUiTask: jsii.String("performFlowUiTask"),
//   		PostgreSqlDataSource: jsii.String("postgreSqlDataSource"),
//   		PrestoDataSource: jsii.String("prestoDataSource"),
//   		PrintReports: jsii.String("printReports"),
//   		PublishWithoutApproval: jsii.String("publishWithoutApproval"),
//   		QBusinessKnowledgeBase: jsii.String("qBusinessKnowledgeBase"),
//   		QuickEventTrigger: jsii.String("quickEventTrigger"),
//   		RadiantDataSource: jsii.String("radiantDataSource"),
//   		RdsDataSource: jsii.String("rdsDataSource"),
//   		RedshiftAutoDiscoveredDataSource: jsii.String("redshiftAutoDiscoveredDataSource"),
//   		RedshiftManualDataSource: jsii.String("redshiftManualDataSource"),
//   		RenameSharedFolders: jsii.String("renameSharedFolders"),
//   		Research: jsii.String("research"),
//   		S3AnalyticsDataSource: jsii.String("s3AnalyticsDataSource"),
//   		S3DataSource: jsii.String("s3DataSource"),
//   		S3KnowledgeBase: jsii.String("s3KnowledgeBase"),
//   		S3TablesDataSource: jsii.String("s3TablesDataSource"),
//   		SalesforceAction: jsii.String("salesforceAction"),
//   		SalesforceDataSource: jsii.String("salesforceDataSource"),
//   		SandPGlobalEnergyAction: jsii.String("sandPGlobalEnergyAction"),
//   		SandPgmiAction: jsii.String("sandPgmiAction"),
//   		SapBillOfMaterialAction: jsii.String("sapBillOfMaterialAction"),
//   		SapBusinessPartnerAction: jsii.String("sapBusinessPartnerAction"),
//   		SapHanaDataSource: jsii.String("sapHanaDataSource"),
//   		SapMaterialStockAction: jsii.String("sapMaterialStockAction"),
//   		SapPhysicalInventoryAction: jsii.String("sapPhysicalInventoryAction"),
//   		SapProductMasterDataAction: jsii.String("sapProductMasterDataAction"),
//   		ScheduleTrigger: jsii.String("scheduleTrigger"),
//   		ServiceNowAction: jsii.String("serviceNowAction"),
//   		ServiceNowDataSource: jsii.String("serviceNowDataSource"),
//   		ShareAdobeAnalyticsDataSource: jsii.String("shareAdobeAnalyticsDataSource"),
//   		ShareAmazonBedrockArsAction: jsii.String("shareAmazonBedrockArsAction"),
//   		ShareAmazonBedrockFsAction: jsii.String("shareAmazonBedrockFsAction"),
//   		ShareAmazonBedrockKrsAction: jsii.String("shareAmazonBedrockKrsAction"),
//   		ShareAmazonSThreeAction: jsii.String("shareAmazonSThreeAction"),
//   		ShareAnalyses: jsii.String("shareAnalyses"),
//   		ShareApps: jsii.String("shareApps"),
//   		ShareAsanaAction: jsii.String("shareAsanaAction"),
//   		ShareAthenaDataSource: jsii.String("shareAthenaDataSource"),
//   		ShareAuroraDataSource: jsii.String("shareAuroraDataSource"),
//   		ShareBambooHrAction: jsii.String("shareBambooHrAction"),
//   		ShareBedrockManagedKnowledgeBase: jsii.String("shareBedrockManagedKnowledgeBase"),
//   		ShareBoxAgentAction: jsii.String("shareBoxAgentAction"),
//   		ShareBoxKnowledgeBase: jsii.String("shareBoxKnowledgeBase"),
//   		ShareCanvaAgentAction: jsii.String("shareCanvaAgentAction"),
//   		ShareChatAgents: jsii.String("shareChatAgents"),
//   		ShareComprehendAction: jsii.String("shareComprehendAction"),
//   		ShareComprehendMedicalAction: jsii.String("shareComprehendMedicalAction"),
//   		ShareConfluenceAction: jsii.String("shareConfluenceAction"),
//   		ShareConfluenceKnowledgeBase: jsii.String("shareConfluenceKnowledgeBase"),
//   		ShareDashboards: jsii.String("shareDashboards"),
//   		ShareDatabricksDataSource: jsii.String("shareDatabricksDataSource"),
//   		ShareDatasets: jsii.String("shareDatasets"),
//   		ShareDataSources: jsii.String("shareDataSources"),
//   		ShareDb2DataSource: jsii.String("shareDb2DataSource"),
//   		ShareDenodoDataSource: jsii.String("shareDenodoDataSource"),
//   		ShareDocumentDbDataSource: jsii.String("shareDocumentDbDataSource"),
//   		ShareDremioDataSource: jsii.String("shareDremioDataSource"),
//   		ShareDynamoDbDataSource: jsii.String("shareDynamoDbDataSource"),
//   		ShareExasolDataSource: jsii.String("shareExasolDataSource"),
//   		ShareFactSetAction: jsii.String("shareFactSetAction"),
//   		ShareFileDataSource: jsii.String("shareFileDataSource"),
//   		ShareGenericHttpAction: jsii.String("shareGenericHttpAction"),
//   		ShareGithubAction: jsii.String("shareGithubAction"),
//   		ShareGitHubDataSource: jsii.String("shareGitHubDataSource"),
//   		ShareGoogleAnalyticsDataSource: jsii.String("shareGoogleAnalyticsDataSource"),
//   		ShareGoogleBigQueryDataSource: jsii.String("shareGoogleBigQueryDataSource"),
//   		ShareGoogleCalendarAction: jsii.String("shareGoogleCalendarAction"),
//   		ShareGoogleDriveKnowledgeBase: jsii.String("shareGoogleDriveKnowledgeBase"),
//   		ShareGoogleSheetsDataSource: jsii.String("shareGoogleSheetsDataSource"),
//   		ShareHubspotAction: jsii.String("shareHubspotAction"),
//   		ShareHuggingFaceAction: jsii.String("shareHuggingFaceAction"),
//   		ShareIdcKnowledgeBase: jsii.String("shareIdcKnowledgeBase"),
//   		ShareImpalaDataSource: jsii.String("shareImpalaDataSource"),
//   		ShareIntercomAction: jsii.String("shareIntercomAction"),
//   		ShareJiraAction: jsii.String("shareJiraAction"),
//   		ShareJiraDataSource: jsii.String("shareJiraDataSource"),
//   		ShareKnowledgeBases: jsii.String("shareKnowledgeBases"),
//   		ShareLinearAction: jsii.String("shareLinearAction"),
//   		ShareMariaDbDataSource: jsii.String("shareMariaDbDataSource"),
//   		ShareMcpAction: jsii.String("shareMcpAction"),
//   		ShareMondayAction: jsii.String("shareMondayAction"),
//   		ShareMongoAtlasDataSource: jsii.String("shareMongoAtlasDataSource"),
//   		ShareMongoDbDataSource: jsii.String("shareMongoDbDataSource"),
//   		ShareMsExchangeAction: jsii.String("shareMsExchangeAction"),
//   		ShareMsTeamsAction: jsii.String("shareMsTeamsAction"),
//   		ShareMySqlDataSource: jsii.String("shareMySqlDataSource"),
//   		ShareNewRelicAction: jsii.String("shareNewRelicAction"),
//   		ShareNotionAction: jsii.String("shareNotionAction"),
//   		ShareOneDriveAction: jsii.String("shareOneDriveAction"),
//   		ShareOneDriveKnowledgeBase: jsii.String("shareOneDriveKnowledgeBase"),
//   		ShareOpenApiAction: jsii.String("shareOpenApiAction"),
//   		ShareOpenSearchDataSource: jsii.String("shareOpenSearchDataSource"),
//   		ShareOracleDataSource: jsii.String("shareOracleDataSource"),
//   		SharePagerDutyAction: jsii.String("sharePagerDutyAction"),
//   		SharePayPalDataSource: jsii.String("sharePayPalDataSource"),
//   		SharePointAction: jsii.String("sharePointAction"),
//   		SharePointKnowledgeBase: jsii.String("sharePointKnowledgeBase"),
//   		SharePostgreSqlDataSource: jsii.String("sharePostgreSqlDataSource"),
//   		SharePrestoDataSource: jsii.String("sharePrestoDataSource"),
//   		ShareQBusinessKnowledgeBase: jsii.String("shareQBusinessKnowledgeBase"),
//   		ShareRadiantDataSource: jsii.String("shareRadiantDataSource"),
//   		ShareRdsDataSource: jsii.String("shareRdsDataSource"),
//   		ShareRedshiftAutoDiscoveredDataSource: jsii.String("shareRedshiftAutoDiscoveredDataSource"),
//   		ShareRedshiftManualDataSource: jsii.String("shareRedshiftManualDataSource"),
//   		ShareS3AnalyticsDataSource: jsii.String("shareS3AnalyticsDataSource"),
//   		ShareS3DataSource: jsii.String("shareS3DataSource"),
//   		ShareS3KnowledgeBase: jsii.String("shareS3KnowledgeBase"),
//   		ShareS3TablesDataSource: jsii.String("shareS3TablesDataSource"),
//   		ShareSalesforceAction: jsii.String("shareSalesforceAction"),
//   		ShareSalesforceDataSource: jsii.String("shareSalesforceDataSource"),
//   		ShareSandPGlobalEnergyAction: jsii.String("shareSandPGlobalEnergyAction"),
//   		ShareSandPgmiAction: jsii.String("shareSandPgmiAction"),
//   		ShareSapBillOfMaterialAction: jsii.String("shareSapBillOfMaterialAction"),
//   		ShareSapBusinessPartnerAction: jsii.String("shareSapBusinessPartnerAction"),
//   		ShareSapHanaDataSource: jsii.String("shareSapHanaDataSource"),
//   		ShareSapMaterialStockAction: jsii.String("shareSapMaterialStockAction"),
//   		ShareSapPhysicalInventoryAction: jsii.String("shareSapPhysicalInventoryAction"),
//   		ShareSapProductMasterDataAction: jsii.String("shareSapProductMasterDataAction"),
//   		ShareServiceNowAction: jsii.String("shareServiceNowAction"),
//   		ShareServiceNowDataSource: jsii.String("shareServiceNowDataSource"),
//   		ShareSharePointAction: jsii.String("shareSharePointAction"),
//   		ShareSharePointKnowledgeBase: jsii.String("shareSharePointKnowledgeBase"),
//   		ShareSlackAction: jsii.String("shareSlackAction"),
//   		ShareSmartsheetAction: jsii.String("shareSmartsheetAction"),
//   		ShareSnowflakeDataSource: jsii.String("shareSnowflakeDataSource"),
//   		ShareSpaces: jsii.String("shareSpaces"),
//   		ShareSparkDataSource: jsii.String("shareSparkDataSource"),
//   		ShareSqlServerDataSource: jsii.String("shareSqlServerDataSource"),
//   		ShareSquareDataSource: jsii.String("shareSquareDataSource"),
//   		ShareStarburstDataSource: jsii.String("shareStarburstDataSource"),
//   		ShareTeradataDataSource: jsii.String("shareTeradataDataSource"),
//   		ShareTextractAction: jsii.String("shareTextractAction"),
//   		ShareTimestreamDataSource: jsii.String("shareTimestreamDataSource"),
//   		ShareTrinoDataSource: jsii.String("shareTrinoDataSource"),
//   		ShareTwitterDataSource: jsii.String("shareTwitterDataSource"),
//   		ShareWebCrawlerKnowledgeBase: jsii.String("shareWebCrawlerKnowledgeBase"),
//   		ShareZendeskAction: jsii.String("shareZendeskAction"),
//   		SlackAction: jsii.String("slackAction"),
//   		SmartsheetAction: jsii.String("smartsheetAction"),
//   		SnowflakeDataSource: jsii.String("snowflakeDataSource"),
//   		Space: jsii.String("space"),
//   		SparkDataSource: jsii.String("sparkDataSource"),
//   		SqlServerDataSource: jsii.String("sqlServerDataSource"),
//   		SquareDataSource: jsii.String("squareDataSource"),
//   		StarburstDataSource: jsii.String("starburstDataSource"),
//   		SubscribeDashboardEmailReports: jsii.String("subscribeDashboardEmailReports"),
//   		TeradataDataSource: jsii.String("teradataDataSource"),
//   		TextractAction: jsii.String("textractAction"),
//   		TimestreamDataSource: jsii.String("timestreamDataSource"),
//   		Topic: jsii.String("topic"),
//   		Trigger: jsii.String("trigger"),
//   		TrinoDataSource: jsii.String("trinoDataSource"),
//   		TwitterDataSource: jsii.String("twitterDataSource"),
//   		UpdateAdobeAnalyticsDataSource: jsii.String("updateAdobeAnalyticsDataSource"),
//   		UpdateAthenaDataSource: jsii.String("updateAthenaDataSource"),
//   		UpdateAuroraDataSource: jsii.String("updateAuroraDataSource"),
//   		UpdateDatabricksDataSource: jsii.String("updateDatabricksDataSource"),
//   		UpdateDb2DataSource: jsii.String("updateDb2DataSource"),
//   		UpdateDenodoDataSource: jsii.String("updateDenodoDataSource"),
//   		UpdateDocumentDbDataSource: jsii.String("updateDocumentDbDataSource"),
//   		UpdateDremioDataSource: jsii.String("updateDremioDataSource"),
//   		UpdateDynamoDbDataSource: jsii.String("updateDynamoDbDataSource"),
//   		UpdateExasolDataSource: jsii.String("updateExasolDataSource"),
//   		UpdateFileDataSource: jsii.String("updateFileDataSource"),
//   		UpdateGitHubDataSource: jsii.String("updateGitHubDataSource"),
//   		UpdateGoogleAnalyticsDataSource: jsii.String("updateGoogleAnalyticsDataSource"),
//   		UpdateGoogleBigQueryDataSource: jsii.String("updateGoogleBigQueryDataSource"),
//   		UpdateGoogleSheetsDataSource: jsii.String("updateGoogleSheetsDataSource"),
//   		UpdateImpalaDataSource: jsii.String("updateImpalaDataSource"),
//   		UpdateJiraDataSource: jsii.String("updateJiraDataSource"),
//   		UpdateMariaDbDataSource: jsii.String("updateMariaDbDataSource"),
//   		UpdateMongoAtlasDataSource: jsii.String("updateMongoAtlasDataSource"),
//   		UpdateMongoDbDataSource: jsii.String("updateMongoDbDataSource"),
//   		UpdateMySqlDataSource: jsii.String("updateMySqlDataSource"),
//   		UpdateOpenSearchDataSource: jsii.String("updateOpenSearchDataSource"),
//   		UpdateOracleDataSource: jsii.String("updateOracleDataSource"),
//   		UpdatePayPalDataSource: jsii.String("updatePayPalDataSource"),
//   		UpdatePostgreSqlDataSource: jsii.String("updatePostgreSqlDataSource"),
//   		UpdatePrestoDataSource: jsii.String("updatePrestoDataSource"),
//   		UpdateRadiantDataSource: jsii.String("updateRadiantDataSource"),
//   		UpdateRdsDataSource: jsii.String("updateRdsDataSource"),
//   		UpdateRedshiftAutoDiscoveredDataSource: jsii.String("updateRedshiftAutoDiscoveredDataSource"),
//   		UpdateRedshiftManualDataSource: jsii.String("updateRedshiftManualDataSource"),
//   		UpdateS3AnalyticsDataSource: jsii.String("updateS3AnalyticsDataSource"),
//   		UpdateS3DataSource: jsii.String("updateS3DataSource"),
//   		UpdateS3TablesDataSource: jsii.String("updateS3TablesDataSource"),
//   		UpdateSalesforceDataSource: jsii.String("updateSalesforceDataSource"),
//   		UpdateSapHanaDataSource: jsii.String("updateSapHanaDataSource"),
//   		UpdateServiceNowDataSource: jsii.String("updateServiceNowDataSource"),
//   		UpdateSnowflakeDataSource: jsii.String("updateSnowflakeDataSource"),
//   		UpdateSparkDataSource: jsii.String("updateSparkDataSource"),
//   		UpdateSqlServerDataSource: jsii.String("updateSqlServerDataSource"),
//   		UpdateSquareDataSource: jsii.String("updateSquareDataSource"),
//   		UpdateStarburstDataSource: jsii.String("updateStarburstDataSource"),
//   		UpdateTeradataDataSource: jsii.String("updateTeradataDataSource"),
//   		UpdateTimestreamDataSource: jsii.String("updateTimestreamDataSource"),
//   		UpdateTrinoDataSource: jsii.String("updateTrinoDataSource"),
//   		UpdateTwitterDataSource: jsii.String("updateTwitterDataSource"),
//   		UseAgentWebSearch: jsii.String("useAgentWebSearch"),
//   		UseAmazonBedrockArsAction: jsii.String("useAmazonBedrockArsAction"),
//   		UseAmazonBedrockFsAction: jsii.String("useAmazonBedrockFsAction"),
//   		UseAmazonBedrockKrsAction: jsii.String("useAmazonBedrockKrsAction"),
//   		UseAmazonSThreeAction: jsii.String("useAmazonSThreeAction"),
//   		UseAsanaAction: jsii.String("useAsanaAction"),
//   		UseBambooHrAction: jsii.String("useBambooHrAction"),
//   		UseBedrockManagedKnowledgeBase: jsii.String("useBedrockManagedKnowledgeBase"),
//   		UseBedrockModels: jsii.String("useBedrockModels"),
//   		UseBoxAgentAction: jsii.String("useBoxAgentAction"),
//   		UseBoxKnowledgeBase: jsii.String("useBoxKnowledgeBase"),
//   		UseBrowserExtension: jsii.String("useBrowserExtension"),
//   		UseCanvaAgentAction: jsii.String("useCanvaAgentAction"),
//   		UseComprehendAction: jsii.String("useComprehendAction"),
//   		UseComprehendMedicalAction: jsii.String("useComprehendMedicalAction"),
//   		UseConfluenceAction: jsii.String("useConfluenceAction"),
//   		UseConfluenceKnowledgeBase: jsii.String("useConfluenceKnowledgeBase"),
//   		UseExcelAddInExtension: jsii.String("useExcelAddInExtension"),
//   		UseFactSetAction: jsii.String("useFactSetAction"),
//   		UseGenericHttpAction: jsii.String("useGenericHttpAction"),
//   		UseGithubAction: jsii.String("useGithubAction"),
//   		UseGoogleCalendarAction: jsii.String("useGoogleCalendarAction"),
//   		UseGoogleDriveKnowledgeBase: jsii.String("useGoogleDriveKnowledgeBase"),
//   		UseHubspotAction: jsii.String("useHubspotAction"),
//   		UseHuggingFaceAction: jsii.String("useHuggingFaceAction"),
//   		UseIdcKnowledgeBase: jsii.String("useIdcKnowledgeBase"),
//   		UseIntercomAction: jsii.String("useIntercomAction"),
//   		UseJiraAction: jsii.String("useJiraAction"),
//   		UseLinearAction: jsii.String("useLinearAction"),
//   		UseMcpAction: jsii.String("useMcpAction"),
//   		UseMondayAction: jsii.String("useMondayAction"),
//   		UseMsExchangeAction: jsii.String("useMsExchangeAction"),
//   		UseMsTeamsAction: jsii.String("useMsTeamsAction"),
//   		UseNewRelicAction: jsii.String("useNewRelicAction"),
//   		UseNotionAction: jsii.String("useNotionAction"),
//   		UseOneDriveAction: jsii.String("useOneDriveAction"),
//   		UseOneDriveKnowledgeBase: jsii.String("useOneDriveKnowledgeBase"),
//   		UseOpenApiAction: jsii.String("useOpenApiAction"),
//   		UseOutlookAddInExtension: jsii.String("useOutlookAddInExtension"),
//   		UsePagerDutyAction: jsii.String("usePagerDutyAction"),
//   		UsePowerpointAddInExtension: jsii.String("usePowerpointAddInExtension"),
//   		UseQBusinessKnowledgeBase: jsii.String("useQBusinessKnowledgeBase"),
//   		UseS3KnowledgeBase: jsii.String("useS3KnowledgeBase"),
//   		UseSalesforceAction: jsii.String("useSalesforceAction"),
//   		UseSandPGlobalEnergyAction: jsii.String("useSandPGlobalEnergyAction"),
//   		UseSandPgmiAction: jsii.String("useSandPgmiAction"),
//   		UseSapBillOfMaterialAction: jsii.String("useSapBillOfMaterialAction"),
//   		UseSapBusinessPartnerAction: jsii.String("useSapBusinessPartnerAction"),
//   		UseSapMaterialStockAction: jsii.String("useSapMaterialStockAction"),
//   		UseSapPhysicalInventoryAction: jsii.String("useSapPhysicalInventoryAction"),
//   		UseSapProductMasterDataAction: jsii.String("useSapProductMasterDataAction"),
//   		UseServiceNowAction: jsii.String("useServiceNowAction"),
//   		UseSharePointAction: jsii.String("useSharePointAction"),
//   		UseSharePointKnowledgeBase: jsii.String("useSharePointKnowledgeBase"),
//   		UseSlackAction: jsii.String("useSlackAction"),
//   		UseSmartsheetAction: jsii.String("useSmartsheetAction"),
//   		UseTextractAction: jsii.String("useTextractAction"),
//   		UseWebCrawlerKnowledgeBase: jsii.String("useWebCrawlerKnowledgeBase"),
//   		UseWordAddInExtension: jsii.String("useWordAddInExtension"),
//   		UseZendeskAction: jsii.String("useZendeskAction"),
//   		ViewAccountSpiceCapacity: jsii.String("viewAccountSpiceCapacity"),
//   		WebCrawlerKnowledgeBase: jsii.String("webCrawlerKnowledgeBase"),
//   		ZendeskAction: jsii.String("zendeskAction"),
//   	},
//   	CustomPermissionsName: jsii.String("customPermissionsName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-custompermissions.html
//
type CfnCustomPermissionsPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCustomPermissionsMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCustomPermissionsPropsMixin
type jsiiProxy_CfnCustomPermissionsPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCustomPermissionsPropsMixin) Props() *CfnCustomPermissionsMixinProps {
	var returns *CfnCustomPermissionsMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCustomPermissionsPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::QuickSight::CustomPermissions`.
func NewCfnCustomPermissionsPropsMixin(props *CfnCustomPermissionsMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCustomPermissionsPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCustomPermissionsPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCustomPermissionsPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnCustomPermissionsPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::QuickSight::CustomPermissions`.
func NewCfnCustomPermissionsPropsMixin_Override(c CfnCustomPermissionsPropsMixin, props *CfnCustomPermissionsMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnCustomPermissionsPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCustomPermissionsPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCustomPermissionsPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnCustomPermissionsPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCustomPermissionsPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_quicksight.CfnCustomPermissionsPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCustomPermissionsPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCustomPermissionsPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

