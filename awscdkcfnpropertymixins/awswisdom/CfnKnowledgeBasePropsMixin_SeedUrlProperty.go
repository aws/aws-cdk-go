package awswisdom


// A URL for crawling.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_wisdom as wisdom } from '@aws-cdk/cfn-property-mixins';
//   const seedUrlProperty: wisdom.CfnKnowledgeBasePropsMixin.SeedUrlProperty = {
//     url: 'url',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-seedurl.html
//
type CfnKnowledgeBasePropsMixin_SeedUrlProperty struct {
	// URL for crawling.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-wisdom-knowledgebase-seedurl.html#cfn-wisdom-knowledgebase-seedurl-url
	//
	Url *string `field:"optional" json:"url" yaml:"url"`
}

