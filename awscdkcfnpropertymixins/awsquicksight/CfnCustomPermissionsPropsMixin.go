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
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnCustomPermissionsPropsMixin = new quicksight.CfnCustomPermissionsPropsMixin({
//     awsAccountId: 'awsAccountId',
//     capabilities: {
//       accessAppsNativeDataStore: 'accessAppsNativeDataStore',
//       action: 'action',
//       addOrRunAnomalyDetectionForAnalyses: 'addOrRunAnomalyDetectionForAnalyses',
//       adobeAnalyticsDataSource: 'adobeAnalyticsDataSource',
//       amazonBedrockArsAction: 'amazonBedrockArsAction',
//       amazonBedrockFsAction: 'amazonBedrockFsAction',
//       amazonBedrockKrsAction: 'amazonBedrockKrsAction',
//       amazonSThreeAction: 'amazonSThreeAction',
//       analysis: 'analysis',
//       approveFlowShareRequests: 'approveFlowShareRequests',
//       apps: 'apps',
//       asanaAction: 'asanaAction',
//       athenaDataSource: 'athenaDataSource',
//       auroraDataSource: 'auroraDataSource',
//       automate: 'automate',
//       bambooHrAction: 'bambooHrAction',
//       bedrockManagedKnowledgeBase: 'bedrockManagedKnowledgeBase',
//       boxAgentAction: 'boxAgentAction',
//       boxKnowledgeBase: 'boxKnowledgeBase',
//       buildCalculatedFieldWithQ: 'buildCalculatedFieldWithQ',
//       canvaAgentAction: 'canvaAgentAction',
//       chatAgent: 'chatAgent',
//       comprehendAction: 'comprehendAction',
//       comprehendMedicalAction: 'comprehendMedicalAction',
//       confluenceAction: 'confluenceAction',
//       confluenceKnowledgeBase: 'confluenceKnowledgeBase',
//       createAdobeAnalyticsDataSource: 'createAdobeAnalyticsDataSource',
//       createAndUpdateAmazonBedrockArsAction: 'createAndUpdateAmazonBedrockArsAction',
//       createAndUpdateAmazonBedrockFsAction: 'createAndUpdateAmazonBedrockFsAction',
//       createAndUpdateAmazonBedrockKrsAction: 'createAndUpdateAmazonBedrockKrsAction',
//       createAndUpdateAmazonSThreeAction: 'createAndUpdateAmazonSThreeAction',
//       createAndUpdateApps: 'createAndUpdateApps',
//       createAndUpdateAsanaAction: 'createAndUpdateAsanaAction',
//       createAndUpdateBambooHrAction: 'createAndUpdateBambooHrAction',
//       createAndUpdateBedrockManagedKnowledgeBase: 'createAndUpdateBedrockManagedKnowledgeBase',
//       createAndUpdateBoxAgentAction: 'createAndUpdateBoxAgentAction',
//       createAndUpdateBoxKnowledgeBase: 'createAndUpdateBoxKnowledgeBase',
//       createAndUpdateCanvaAgentAction: 'createAndUpdateCanvaAgentAction',
//       createAndUpdateComprehendAction: 'createAndUpdateComprehendAction',
//       createAndUpdateComprehendMedicalAction: 'createAndUpdateComprehendMedicalAction',
//       createAndUpdateConfluenceAction: 'createAndUpdateConfluenceAction',
//       createAndUpdateConfluenceKnowledgeBase: 'createAndUpdateConfluenceKnowledgeBase',
//       createAndUpdateDashboardEmailReports: 'createAndUpdateDashboardEmailReports',
//       createAndUpdateDatasets: 'createAndUpdateDatasets',
//       createAndUpdateDataSources: 'createAndUpdateDataSources',
//       createAndUpdateFactSetAction: 'createAndUpdateFactSetAction',
//       createAndUpdateGenericHttpAction: 'createAndUpdateGenericHttpAction',
//       createAndUpdateGithubAction: 'createAndUpdateGithubAction',
//       createAndUpdateGoogleCalendarAction: 'createAndUpdateGoogleCalendarAction',
//       createAndUpdateGoogleDriveKnowledgeBase: 'createAndUpdateGoogleDriveKnowledgeBase',
//       createAndUpdateHubspotAction: 'createAndUpdateHubspotAction',
//       createAndUpdateHuggingFaceAction: 'createAndUpdateHuggingFaceAction',
//       createAndUpdateIdcKnowledgeBase: 'createAndUpdateIdcKnowledgeBase',
//       createAndUpdateIntercomAction: 'createAndUpdateIntercomAction',
//       createAndUpdateJiraAction: 'createAndUpdateJiraAction',
//       createAndUpdateKnowledgeBases: 'createAndUpdateKnowledgeBases',
//       createAndUpdateLinearAction: 'createAndUpdateLinearAction',
//       createAndUpdateMcpAction: 'createAndUpdateMcpAction',
//       createAndUpdateMondayAction: 'createAndUpdateMondayAction',
//       createAndUpdateMsExchangeAction: 'createAndUpdateMsExchangeAction',
//       createAndUpdateMsTeamsAction: 'createAndUpdateMsTeamsAction',
//       createAndUpdateNewRelicAction: 'createAndUpdateNewRelicAction',
//       createAndUpdateNotionAction: 'createAndUpdateNotionAction',
//       createAndUpdateOneDriveAction: 'createAndUpdateOneDriveAction',
//       createAndUpdateOneDriveKnowledgeBase: 'createAndUpdateOneDriveKnowledgeBase',
//       createAndUpdateOpenApiAction: 'createAndUpdateOpenApiAction',
//       createAndUpdatePagerDutyAction: 'createAndUpdatePagerDutyAction',
//       createAndUpdateQBusinessKnowledgeBase: 'createAndUpdateQBusinessKnowledgeBase',
//       createAndUpdateS3KnowledgeBase: 'createAndUpdateS3KnowledgeBase',
//       createAndUpdateSalesforceAction: 'createAndUpdateSalesforceAction',
//       createAndUpdateSandPGlobalEnergyAction: 'createAndUpdateSandPGlobalEnergyAction',
//       createAndUpdateSandPgmiAction: 'createAndUpdateSandPgmiAction',
//       createAndUpdateSapBillOfMaterialAction: 'createAndUpdateSapBillOfMaterialAction',
//       createAndUpdateSapBusinessPartnerAction: 'createAndUpdateSapBusinessPartnerAction',
//       createAndUpdateSapMaterialStockAction: 'createAndUpdateSapMaterialStockAction',
//       createAndUpdateSapPhysicalInventoryAction: 'createAndUpdateSapPhysicalInventoryAction',
//       createAndUpdateSapProductMasterDataAction: 'createAndUpdateSapProductMasterDataAction',
//       createAndUpdateServiceNowAction: 'createAndUpdateServiceNowAction',
//       createAndUpdateSharePointAction: 'createAndUpdateSharePointAction',
//       createAndUpdateSharePointKnowledgeBase: 'createAndUpdateSharePointKnowledgeBase',
//       createAndUpdateSlackAction: 'createAndUpdateSlackAction',
//       createAndUpdateSmartsheetAction: 'createAndUpdateSmartsheetAction',
//       createAndUpdateTextractAction: 'createAndUpdateTextractAction',
//       createAndUpdateThemes: 'createAndUpdateThemes',
//       createAndUpdateThresholdAlerts: 'createAndUpdateThresholdAlerts',
//       createAndUpdateWebCrawlerKnowledgeBase: 'createAndUpdateWebCrawlerKnowledgeBase',
//       createAndUpdateZendeskAction: 'createAndUpdateZendeskAction',
//       createAthenaDataSource: 'createAthenaDataSource',
//       createAuroraDataSource: 'createAuroraDataSource',
//       createChatAgents: 'createChatAgents',
//       createDashboardExecutiveSummaryWithQ: 'createDashboardExecutiveSummaryWithQ',
//       createDatabricksDataSource: 'createDatabricksDataSource',
//       createDb2DataSource: 'createDb2DataSource',
//       createDenodoDataSource: 'createDenodoDataSource',
//       createDocumentDbDataSource: 'createDocumentDbDataSource',
//       createDremioDataSource: 'createDremioDataSource',
//       createDynamoDbDataSource: 'createDynamoDbDataSource',
//       createExasolDataSource: 'createExasolDataSource',
//       createFileDataSource: 'createFileDataSource',
//       createGitHubDataSource: 'createGitHubDataSource',
//       createGoogleAnalyticsDataSource: 'createGoogleAnalyticsDataSource',
//       createGoogleBigQueryDataSource: 'createGoogleBigQueryDataSource',
//       createGoogleSheetsDataSource: 'createGoogleSheetsDataSource',
//       createImpalaDataSource: 'createImpalaDataSource',
//       createJiraDataSource: 'createJiraDataSource',
//       createMariaDbDataSource: 'createMariaDbDataSource',
//       createMongoAtlasDataSource: 'createMongoAtlasDataSource',
//       createMongoDbDataSource: 'createMongoDbDataSource',
//       createMySqlDataSource: 'createMySqlDataSource',
//       createOpenSearchDataSource: 'createOpenSearchDataSource',
//       createOracleDataSource: 'createOracleDataSource',
//       createPayPalDataSource: 'createPayPalDataSource',
//       createPostgreSqlDataSource: 'createPostgreSqlDataSource',
//       createPrestoDataSource: 'createPrestoDataSource',
//       createRadiantDataSource: 'createRadiantDataSource',
//       createRdsDataSource: 'createRdsDataSource',
//       createRedshiftAutoDiscoveredDataSource: 'createRedshiftAutoDiscoveredDataSource',
//       createRedshiftManualDataSource: 'createRedshiftManualDataSource',
//       createS3AnalyticsDataSource: 'createS3AnalyticsDataSource',
//       createS3DataSource: 'createS3DataSource',
//       createS3TablesDataSource: 'createS3TablesDataSource',
//       createSalesforceDataSource: 'createSalesforceDataSource',
//       createSapHanaDataSource: 'createSapHanaDataSource',
//       createServiceNowDataSource: 'createServiceNowDataSource',
//       createSharedFolders: 'createSharedFolders',
//       createSnowflakeDataSource: 'createSnowflakeDataSource',
//       createSpaces: 'createSpaces',
//       createSparkDataSource: 'createSparkDataSource',
//       createSpiceDataset: 'createSpiceDataset',
//       createSqlServerDataSource: 'createSqlServerDataSource',
//       createSquareDataSource: 'createSquareDataSource',
//       createStarburstDataSource: 'createStarburstDataSource',
//       createTeradataDataSource: 'createTeradataDataSource',
//       createTimestreamDataSource: 'createTimestreamDataSource',
//       createTrinoDataSource: 'createTrinoDataSource',
//       createTwitterDataSource: 'createTwitterDataSource',
//       dashboard: 'dashboard',
//       databricksDataSource: 'databricksDataSource',
//       db2DataSource: 'db2DataSource',
//       denodoDataSource: 'denodoDataSource',
//       documentDbDataSource: 'documentDbDataSource',
//       dremioDataSource: 'dremioDataSource',
//       dynamoDbDataSource: 'dynamoDbDataSource',
//       editVisualWithQ: 'editVisualWithQ',
//       exasolDataSource: 'exasolDataSource',
//       exportToCsv: 'exportToCsv',
//       exportToCsvInScheduledReports: 'exportToCsvInScheduledReports',
//       exportToExcel: 'exportToExcel',
//       exportToExcelInScheduledReports: 'exportToExcelInScheduledReports',
//       exportToPdf: 'exportToPdf',
//       exportToPdfInScheduledReports: 'exportToPdfInScheduledReports',
//       extension: 'extension',
//       factSetAction: 'factSetAction',
//       fileDataSource: 'fileDataSource',
//       flow: 'flow',
//       genericHttpAction: 'genericHttpAction',
//       githubAction: 'githubAction',
//       gitHubDataSource: 'gitHubDataSource',
//       googleAnalyticsDataSource: 'googleAnalyticsDataSource',
//       googleBigQueryDataSource: 'googleBigQueryDataSource',
//       googleCalendarAction: 'googleCalendarAction',
//       googleDriveKnowledgeBase: 'googleDriveKnowledgeBase',
//       googleSheetsDataSource: 'googleSheetsDataSource',
//       hubspotAction: 'hubspotAction',
//       huggingFaceAction: 'huggingFaceAction',
//       idcKnowledgeBase: 'idcKnowledgeBase',
//       impalaDataSource: 'impalaDataSource',
//       inboundEmailTrigger: 'inboundEmailTrigger',
//       includeContentInScheduledReportsEmail: 'includeContentInScheduledReportsEmail',
//       intercomAction: 'intercomAction',
//       invokeAppsAiInference: 'invokeAppsAiInference',
//       jiraAction: 'jiraAction',
//       jiraDataSource: 'jiraDataSource',
//       knowledgeBase: 'knowledgeBase',
//       linearAction: 'linearAction',
//       manageSharedFolders: 'manageSharedFolders',
//       mariaDbDataSource: 'mariaDbDataSource',
//       mcpAction: 'mcpAction',
//       mondayAction: 'mondayAction',
//       mongoAtlasDataSource: 'mongoAtlasDataSource',
//       mongoDbDataSource: 'mongoDbDataSource',
//       msExchangeAction: 'msExchangeAction',
//       msTeamsAction: 'msTeamsAction',
//       mySqlDataSource: 'mySqlDataSource',
//       newRelicAction: 'newRelicAction',
//       notionAction: 'notionAction',
//       oneDriveAction: 'oneDriveAction',
//       oneDriveKnowledgeBase: 'oneDriveKnowledgeBase',
//       openApiAction: 'openApiAction',
//       openSearchDataSource: 'openSearchDataSource',
//       oracleDataSource: 'oracleDataSource',
//       pagerDutyAction: 'pagerDutyAction',
//       payPalDataSource: 'payPalDataSource',
//       performFlowUiTask: 'performFlowUiTask',
//       postgreSqlDataSource: 'postgreSqlDataSource',
//       prestoDataSource: 'prestoDataSource',
//       printReports: 'printReports',
//       publishWithoutApproval: 'publishWithoutApproval',
//       qBusinessKnowledgeBase: 'qBusinessKnowledgeBase',
//       quickEventTrigger: 'quickEventTrigger',
//       radiantDataSource: 'radiantDataSource',
//       rdsDataSource: 'rdsDataSource',
//       redshiftAutoDiscoveredDataSource: 'redshiftAutoDiscoveredDataSource',
//       redshiftManualDataSource: 'redshiftManualDataSource',
//       renameSharedFolders: 'renameSharedFolders',
//       research: 'research',
//       s3AnalyticsDataSource: 's3AnalyticsDataSource',
//       s3DataSource: 's3DataSource',
//       s3KnowledgeBase: 's3KnowledgeBase',
//       s3TablesDataSource: 's3TablesDataSource',
//       salesforceAction: 'salesforceAction',
//       salesforceDataSource: 'salesforceDataSource',
//       sandPGlobalEnergyAction: 'sandPGlobalEnergyAction',
//       sandPgmiAction: 'sandPgmiAction',
//       sapBillOfMaterialAction: 'sapBillOfMaterialAction',
//       sapBusinessPartnerAction: 'sapBusinessPartnerAction',
//       sapHanaDataSource: 'sapHanaDataSource',
//       sapMaterialStockAction: 'sapMaterialStockAction',
//       sapPhysicalInventoryAction: 'sapPhysicalInventoryAction',
//       sapProductMasterDataAction: 'sapProductMasterDataAction',
//       scheduleTrigger: 'scheduleTrigger',
//       serviceNowAction: 'serviceNowAction',
//       serviceNowDataSource: 'serviceNowDataSource',
//       shareAdobeAnalyticsDataSource: 'shareAdobeAnalyticsDataSource',
//       shareAmazonBedrockArsAction: 'shareAmazonBedrockArsAction',
//       shareAmazonBedrockFsAction: 'shareAmazonBedrockFsAction',
//       shareAmazonBedrockKrsAction: 'shareAmazonBedrockKrsAction',
//       shareAmazonSThreeAction: 'shareAmazonSThreeAction',
//       shareAnalyses: 'shareAnalyses',
//       shareApps: 'shareApps',
//       shareAsanaAction: 'shareAsanaAction',
//       shareAthenaDataSource: 'shareAthenaDataSource',
//       shareAuroraDataSource: 'shareAuroraDataSource',
//       shareBambooHrAction: 'shareBambooHrAction',
//       shareBedrockManagedKnowledgeBase: 'shareBedrockManagedKnowledgeBase',
//       shareBoxAgentAction: 'shareBoxAgentAction',
//       shareBoxKnowledgeBase: 'shareBoxKnowledgeBase',
//       shareCanvaAgentAction: 'shareCanvaAgentAction',
//       shareChatAgents: 'shareChatAgents',
//       shareComprehendAction: 'shareComprehendAction',
//       shareComprehendMedicalAction: 'shareComprehendMedicalAction',
//       shareConfluenceAction: 'shareConfluenceAction',
//       shareConfluenceKnowledgeBase: 'shareConfluenceKnowledgeBase',
//       shareDashboards: 'shareDashboards',
//       shareDatabricksDataSource: 'shareDatabricksDataSource',
//       shareDatasets: 'shareDatasets',
//       shareDataSources: 'shareDataSources',
//       shareDb2DataSource: 'shareDb2DataSource',
//       shareDenodoDataSource: 'shareDenodoDataSource',
//       shareDocumentDbDataSource: 'shareDocumentDbDataSource',
//       shareDremioDataSource: 'shareDremioDataSource',
//       shareDynamoDbDataSource: 'shareDynamoDbDataSource',
//       shareExasolDataSource: 'shareExasolDataSource',
//       shareFactSetAction: 'shareFactSetAction',
//       shareFileDataSource: 'shareFileDataSource',
//       shareGenericHttpAction: 'shareGenericHttpAction',
//       shareGithubAction: 'shareGithubAction',
//       shareGitHubDataSource: 'shareGitHubDataSource',
//       shareGoogleAnalyticsDataSource: 'shareGoogleAnalyticsDataSource',
//       shareGoogleBigQueryDataSource: 'shareGoogleBigQueryDataSource',
//       shareGoogleCalendarAction: 'shareGoogleCalendarAction',
//       shareGoogleDriveKnowledgeBase: 'shareGoogleDriveKnowledgeBase',
//       shareGoogleSheetsDataSource: 'shareGoogleSheetsDataSource',
//       shareHubspotAction: 'shareHubspotAction',
//       shareHuggingFaceAction: 'shareHuggingFaceAction',
//       shareIdcKnowledgeBase: 'shareIdcKnowledgeBase',
//       shareImpalaDataSource: 'shareImpalaDataSource',
//       shareIntercomAction: 'shareIntercomAction',
//       shareJiraAction: 'shareJiraAction',
//       shareJiraDataSource: 'shareJiraDataSource',
//       shareKnowledgeBases: 'shareKnowledgeBases',
//       shareLinearAction: 'shareLinearAction',
//       shareMariaDbDataSource: 'shareMariaDbDataSource',
//       shareMcpAction: 'shareMcpAction',
//       shareMondayAction: 'shareMondayAction',
//       shareMongoAtlasDataSource: 'shareMongoAtlasDataSource',
//       shareMongoDbDataSource: 'shareMongoDbDataSource',
//       shareMsExchangeAction: 'shareMsExchangeAction',
//       shareMsTeamsAction: 'shareMsTeamsAction',
//       shareMySqlDataSource: 'shareMySqlDataSource',
//       shareNewRelicAction: 'shareNewRelicAction',
//       shareNotionAction: 'shareNotionAction',
//       shareOneDriveAction: 'shareOneDriveAction',
//       shareOneDriveKnowledgeBase: 'shareOneDriveKnowledgeBase',
//       shareOpenApiAction: 'shareOpenApiAction',
//       shareOpenSearchDataSource: 'shareOpenSearchDataSource',
//       shareOracleDataSource: 'shareOracleDataSource',
//       sharePagerDutyAction: 'sharePagerDutyAction',
//       sharePayPalDataSource: 'sharePayPalDataSource',
//       sharePointAction: 'sharePointAction',
//       sharePointKnowledgeBase: 'sharePointKnowledgeBase',
//       sharePostgreSqlDataSource: 'sharePostgreSqlDataSource',
//       sharePrestoDataSource: 'sharePrestoDataSource',
//       shareQBusinessKnowledgeBase: 'shareQBusinessKnowledgeBase',
//       shareRadiantDataSource: 'shareRadiantDataSource',
//       shareRdsDataSource: 'shareRdsDataSource',
//       shareRedshiftAutoDiscoveredDataSource: 'shareRedshiftAutoDiscoveredDataSource',
//       shareRedshiftManualDataSource: 'shareRedshiftManualDataSource',
//       shareS3AnalyticsDataSource: 'shareS3AnalyticsDataSource',
//       shareS3DataSource: 'shareS3DataSource',
//       shareS3KnowledgeBase: 'shareS3KnowledgeBase',
//       shareS3TablesDataSource: 'shareS3TablesDataSource',
//       shareSalesforceAction: 'shareSalesforceAction',
//       shareSalesforceDataSource: 'shareSalesforceDataSource',
//       shareSandPGlobalEnergyAction: 'shareSandPGlobalEnergyAction',
//       shareSandPgmiAction: 'shareSandPgmiAction',
//       shareSapBillOfMaterialAction: 'shareSapBillOfMaterialAction',
//       shareSapBusinessPartnerAction: 'shareSapBusinessPartnerAction',
//       shareSapHanaDataSource: 'shareSapHanaDataSource',
//       shareSapMaterialStockAction: 'shareSapMaterialStockAction',
//       shareSapPhysicalInventoryAction: 'shareSapPhysicalInventoryAction',
//       shareSapProductMasterDataAction: 'shareSapProductMasterDataAction',
//       shareServiceNowAction: 'shareServiceNowAction',
//       shareServiceNowDataSource: 'shareServiceNowDataSource',
//       shareSharePointAction: 'shareSharePointAction',
//       shareSharePointKnowledgeBase: 'shareSharePointKnowledgeBase',
//       shareSlackAction: 'shareSlackAction',
//       shareSmartsheetAction: 'shareSmartsheetAction',
//       shareSnowflakeDataSource: 'shareSnowflakeDataSource',
//       shareSpaces: 'shareSpaces',
//       shareSparkDataSource: 'shareSparkDataSource',
//       shareSqlServerDataSource: 'shareSqlServerDataSource',
//       shareSquareDataSource: 'shareSquareDataSource',
//       shareStarburstDataSource: 'shareStarburstDataSource',
//       shareTeradataDataSource: 'shareTeradataDataSource',
//       shareTextractAction: 'shareTextractAction',
//       shareTimestreamDataSource: 'shareTimestreamDataSource',
//       shareTrinoDataSource: 'shareTrinoDataSource',
//       shareTwitterDataSource: 'shareTwitterDataSource',
//       shareWebCrawlerKnowledgeBase: 'shareWebCrawlerKnowledgeBase',
//       shareZendeskAction: 'shareZendeskAction',
//       slackAction: 'slackAction',
//       smartsheetAction: 'smartsheetAction',
//       snowflakeDataSource: 'snowflakeDataSource',
//       space: 'space',
//       sparkDataSource: 'sparkDataSource',
//       sqlServerDataSource: 'sqlServerDataSource',
//       squareDataSource: 'squareDataSource',
//       starburstDataSource: 'starburstDataSource',
//       subscribeDashboardEmailReports: 'subscribeDashboardEmailReports',
//       teradataDataSource: 'teradataDataSource',
//       textractAction: 'textractAction',
//       timestreamDataSource: 'timestreamDataSource',
//       topic: 'topic',
//       trigger: 'trigger',
//       trinoDataSource: 'trinoDataSource',
//       twitterDataSource: 'twitterDataSource',
//       updateAdobeAnalyticsDataSource: 'updateAdobeAnalyticsDataSource',
//       updateAthenaDataSource: 'updateAthenaDataSource',
//       updateAuroraDataSource: 'updateAuroraDataSource',
//       updateDatabricksDataSource: 'updateDatabricksDataSource',
//       updateDb2DataSource: 'updateDb2DataSource',
//       updateDenodoDataSource: 'updateDenodoDataSource',
//       updateDocumentDbDataSource: 'updateDocumentDbDataSource',
//       updateDremioDataSource: 'updateDremioDataSource',
//       updateDynamoDbDataSource: 'updateDynamoDbDataSource',
//       updateExasolDataSource: 'updateExasolDataSource',
//       updateFileDataSource: 'updateFileDataSource',
//       updateGitHubDataSource: 'updateGitHubDataSource',
//       updateGoogleAnalyticsDataSource: 'updateGoogleAnalyticsDataSource',
//       updateGoogleBigQueryDataSource: 'updateGoogleBigQueryDataSource',
//       updateGoogleSheetsDataSource: 'updateGoogleSheetsDataSource',
//       updateImpalaDataSource: 'updateImpalaDataSource',
//       updateJiraDataSource: 'updateJiraDataSource',
//       updateMariaDbDataSource: 'updateMariaDbDataSource',
//       updateMongoAtlasDataSource: 'updateMongoAtlasDataSource',
//       updateMongoDbDataSource: 'updateMongoDbDataSource',
//       updateMySqlDataSource: 'updateMySqlDataSource',
//       updateOpenSearchDataSource: 'updateOpenSearchDataSource',
//       updateOracleDataSource: 'updateOracleDataSource',
//       updatePayPalDataSource: 'updatePayPalDataSource',
//       updatePostgreSqlDataSource: 'updatePostgreSqlDataSource',
//       updatePrestoDataSource: 'updatePrestoDataSource',
//       updateRadiantDataSource: 'updateRadiantDataSource',
//       updateRdsDataSource: 'updateRdsDataSource',
//       updateRedshiftAutoDiscoveredDataSource: 'updateRedshiftAutoDiscoveredDataSource',
//       updateRedshiftManualDataSource: 'updateRedshiftManualDataSource',
//       updateS3AnalyticsDataSource: 'updateS3AnalyticsDataSource',
//       updateS3DataSource: 'updateS3DataSource',
//       updateS3TablesDataSource: 'updateS3TablesDataSource',
//       updateSalesforceDataSource: 'updateSalesforceDataSource',
//       updateSapHanaDataSource: 'updateSapHanaDataSource',
//       updateServiceNowDataSource: 'updateServiceNowDataSource',
//       updateSnowflakeDataSource: 'updateSnowflakeDataSource',
//       updateSparkDataSource: 'updateSparkDataSource',
//       updateSqlServerDataSource: 'updateSqlServerDataSource',
//       updateSquareDataSource: 'updateSquareDataSource',
//       updateStarburstDataSource: 'updateStarburstDataSource',
//       updateTeradataDataSource: 'updateTeradataDataSource',
//       updateTimestreamDataSource: 'updateTimestreamDataSource',
//       updateTrinoDataSource: 'updateTrinoDataSource',
//       updateTwitterDataSource: 'updateTwitterDataSource',
//       useAgentWebSearch: 'useAgentWebSearch',
//       useAmazonBedrockArsAction: 'useAmazonBedrockArsAction',
//       useAmazonBedrockFsAction: 'useAmazonBedrockFsAction',
//       useAmazonBedrockKrsAction: 'useAmazonBedrockKrsAction',
//       useAmazonSThreeAction: 'useAmazonSThreeAction',
//       useAsanaAction: 'useAsanaAction',
//       useBambooHrAction: 'useBambooHrAction',
//       useBedrockManagedKnowledgeBase: 'useBedrockManagedKnowledgeBase',
//       useBedrockModels: 'useBedrockModels',
//       useBoxAgentAction: 'useBoxAgentAction',
//       useBoxKnowledgeBase: 'useBoxKnowledgeBase',
//       useBrowserExtension: 'useBrowserExtension',
//       useCanvaAgentAction: 'useCanvaAgentAction',
//       useComprehendAction: 'useComprehendAction',
//       useComprehendMedicalAction: 'useComprehendMedicalAction',
//       useConfluenceAction: 'useConfluenceAction',
//       useConfluenceKnowledgeBase: 'useConfluenceKnowledgeBase',
//       useExcelAddInExtension: 'useExcelAddInExtension',
//       useFactSetAction: 'useFactSetAction',
//       useGenericHttpAction: 'useGenericHttpAction',
//       useGithubAction: 'useGithubAction',
//       useGoogleCalendarAction: 'useGoogleCalendarAction',
//       useGoogleDriveKnowledgeBase: 'useGoogleDriveKnowledgeBase',
//       useHubspotAction: 'useHubspotAction',
//       useHuggingFaceAction: 'useHuggingFaceAction',
//       useIdcKnowledgeBase: 'useIdcKnowledgeBase',
//       useIntercomAction: 'useIntercomAction',
//       useJiraAction: 'useJiraAction',
//       useLinearAction: 'useLinearAction',
//       useMcpAction: 'useMcpAction',
//       useMondayAction: 'useMondayAction',
//       useMsExchangeAction: 'useMsExchangeAction',
//       useMsTeamsAction: 'useMsTeamsAction',
//       useNewRelicAction: 'useNewRelicAction',
//       useNotionAction: 'useNotionAction',
//       useOneDriveAction: 'useOneDriveAction',
//       useOneDriveKnowledgeBase: 'useOneDriveKnowledgeBase',
//       useOpenApiAction: 'useOpenApiAction',
//       useOutlookAddInExtension: 'useOutlookAddInExtension',
//       usePagerDutyAction: 'usePagerDutyAction',
//       usePowerpointAddInExtension: 'usePowerpointAddInExtension',
//       useQBusinessKnowledgeBase: 'useQBusinessKnowledgeBase',
//       useS3KnowledgeBase: 'useS3KnowledgeBase',
//       useSalesforceAction: 'useSalesforceAction',
//       useSandPGlobalEnergyAction: 'useSandPGlobalEnergyAction',
//       useSandPgmiAction: 'useSandPgmiAction',
//       useSapBillOfMaterialAction: 'useSapBillOfMaterialAction',
//       useSapBusinessPartnerAction: 'useSapBusinessPartnerAction',
//       useSapMaterialStockAction: 'useSapMaterialStockAction',
//       useSapPhysicalInventoryAction: 'useSapPhysicalInventoryAction',
//       useSapProductMasterDataAction: 'useSapProductMasterDataAction',
//       useServiceNowAction: 'useServiceNowAction',
//       useSharePointAction: 'useSharePointAction',
//       useSharePointKnowledgeBase: 'useSharePointKnowledgeBase',
//       useSlackAction: 'useSlackAction',
//       useSmartsheetAction: 'useSmartsheetAction',
//       useTextractAction: 'useTextractAction',
//       useWebCrawlerKnowledgeBase: 'useWebCrawlerKnowledgeBase',
//       useWordAddInExtension: 'useWordAddInExtension',
//       useZendeskAction: 'useZendeskAction',
//       viewAccountSpiceCapacity: 'viewAccountSpiceCapacity',
//       webCrawlerKnowledgeBase: 'webCrawlerKnowledgeBase',
//       zendeskAction: 'zendeskAction',
//     },
//     customPermissionsName: 'customPermissionsName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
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

