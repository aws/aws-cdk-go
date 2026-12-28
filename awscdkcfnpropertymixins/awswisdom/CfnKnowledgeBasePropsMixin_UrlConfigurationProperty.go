package awswisdom


// The configuration of the URL/URLs for the web content that you want to crawl.
//
// You should be authorized to crawl the URLs.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const urlConfigurationProperty: wisdom.CfnKnowledgeBasePropsMixin.UrlConfigurationProperty = {
//     seedUrls: [{
//       url: 'url',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-urlconfiguration.html
//
type CfnKnowledgeBasePropsMixin_UrlConfigurationProperty struct {
	// List of URLs for crawling.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-urlconfiguration.html#cfn-wisdom-knowledgebase-urlconfiguration-seedurls
	//
	SeedUrls interface{} `field:"optional" json:"seedUrls" yaml:"seedUrls"`
}

