package awswisdom


// Configuration information about the external data source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const sourceConfigurationProperty: wisdom.CfnKnowledgeBasePropsMixin.SourceConfigurationProperty = {
//     appIntegrations: {
//       appIntegrationArn: 'appIntegrationArn',
//       objectFields: ['objectFields'],
//     },
//     managedSourceConfiguration: {
//       webCrawlerConfiguration: {
//         crawlerLimits: {
//           rateLimit: 123,
//         },
//         exclusionFilters: ['exclusionFilters'],
//         inclusionFilters: ['inclusionFilters'],
//         scope: 'scope',
//         urlConfiguration: {
//           seedUrls: [{
//             url: 'url',
//           }],
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-sourceconfiguration.html
//
type CfnKnowledgeBasePropsMixin_SourceConfigurationProperty struct {
	// Configuration information for Amazon AppIntegrations to automatically ingest content.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-sourceconfiguration.html#cfn-wisdom-knowledgebase-sourceconfiguration-appintegrations
	//
	AppIntegrations interface{} `field:"optional" json:"appIntegrations" yaml:"appIntegrations"`
	// Source configuration for managed resources.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-sourceconfiguration.html#cfn-wisdom-knowledgebase-sourceconfiguration-managedsourceconfiguration
	//
	ManagedSourceConfiguration interface{} `field:"optional" json:"managedSourceConfiguration" yaml:"managedSourceConfiguration"`
}

