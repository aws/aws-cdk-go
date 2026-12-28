package awswisdom


// Source configuration for managed resources.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const managedSourceConfigurationProperty: wisdom.CfnKnowledgeBasePropsMixin.ManagedSourceConfigurationProperty = {
//     webCrawlerConfiguration: {
//       crawlerLimits: {
//         rateLimit: 123,
//       },
//       exclusionFilters: ['exclusionFilters'],
//       inclusionFilters: ['inclusionFilters'],
//       scope: 'scope',
//       urlConfiguration: {
//         seedUrls: [{
//           url: 'url',
//         }],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-managedsourceconfiguration.html
//
type CfnKnowledgeBasePropsMixin_ManagedSourceConfigurationProperty struct {
	// Configuration data for web crawler data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-managedsourceconfiguration.html#cfn-wisdom-knowledgebase-managedsourceconfiguration-webcrawlerconfiguration
	//
	WebCrawlerConfiguration interface{} `field:"optional" json:"webCrawlerConfiguration" yaml:"webCrawlerConfiguration"`
}

